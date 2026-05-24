package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Student struct {
	Name        string
	Scores      map[string]float64
	TotalScore  float64
	Rank        int
}

type WeightConfig struct {
	Weights map[string]float64
}

func parseWeight(weightStr string) (*WeightConfig, error) {
	config := &WeightConfig{
		Weights: make(map[string]float64),
	}
	if weightStr == "" {
		return config, nil
	}
	parts := strings.Split(weightStr, ",")
	for _, part := range parts {
		kv := strings.SplitN(part, ":", 2)
		if len(kv) != 2 {
			return nil, fmt.Errorf("权重格式错误: %s，应为 科目:权重", part)
		}
		subject := strings.TrimSpace(kv[0])
		weight, err := strconv.ParseFloat(strings.TrimSpace(kv[1]), 64)
		if err != nil {
			return nil, fmt.Errorf("权重值解析失败: %s", kv[1])
		}
		if weight < 0 || weight > 1 {
			return nil, fmt.Errorf("权重值应在0-1之间: %s", kv[1])
		}
		config.Weights[subject] = weight
	}
	return config, nil
}

func readInput(config *WeightConfig) ([]*Student, []string, error) {
	var students []*Student
	var subjects []string
	subjectSet := make(map[string]bool)

	scanner := bufio.NewScanner(os.Stdin)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 2 {
			return nil, nil, fmt.Errorf("第%d行格式错误，应为: 姓名 成绩1 [成绩2 ...]", lineNum)
		}

		student := &Student{
			Name:   fields[0],
			Scores: make(map[string]float64),
		}

		if len(config.Weights) > 0 {
			if len(fields)-1 != len(config.Weights) {
				return nil, nil, fmt.Errorf("第%d行成绩数量(%d)与权重科目数(%d)不匹配", lineNum, len(fields)-1, len(config.Weights))
			}
			subjects = make([]string, 0, len(config.Weights))
			for k := range config.Weights {
				subjects = append(subjects, k)
			}
			sort.Strings(subjects)
			for i, subject := range subjects {
				score, err := strconv.ParseFloat(fields[i+1], 64)
				if err != nil {
					return nil, nil, fmt.Errorf("第%d行成绩解析失败: %s", lineNum, fields[i+1])
				}
				student.Scores[subject] = score
			}
		} else {
			if len(subjects) == 0 {
				for i := 1; i < len(fields); i++ {
					subjects = append(subjects, fmt.Sprintf("科目%d", i))
				}
			}
			if len(fields)-1 != len(subjects) {
				return nil, nil, fmt.Errorf("第%d行成绩数量(%d)与第一行(%d)不匹配", lineNum, len(fields)-1, len(subjects))
			}
			for i, subject := range subjects {
				score, err := strconv.ParseFloat(fields[i+1], 64)
				if err != nil {
					return nil, nil, fmt.Errorf("第%d行成绩解析失败: %s", lineNum, fields[i+1])
				}
				student.Scores[subject] = score
			}
		}

		for subject := range student.Scores {
			if !subjectSet[subject] {
				subjectSet[subject] = true
			}
		}

		students = append(students, student)
	}

	if err := scanner.Err(); err != nil {
		return nil, nil, fmt.Errorf("读取输入失败: %v", err)
	}

	if len(students) == 0 {
		return nil, nil, fmt.Errorf("未读取到任何学生数据")
	}

	if len(config.Weights) == 0 {
		for _, subject := range subjects {
			config.Weights[subject] = 1.0 / float64(len(subjects))
		}
	}

	return students, subjects, nil
}

func calculateTotal(students []*Student, config *WeightConfig) {
	for _, student := range students {
		var total float64
		for subject, weight := range config.Weights {
			if score, ok := student.Scores[subject]; ok {
				total += score * weight
			}
		}
		student.TotalScore = total
	}
}

func calculateRank(students []*Student) {
	sort.Slice(students, func(i, j int) bool {
		if students[i].TotalScore != students[j].TotalScore {
			return students[i].TotalScore > students[j].TotalScore
		}
		return students[i].Name < students[j].Name
	})

	for i := range students {
		if i > 0 && students[i].TotalScore == students[i-1].TotalScore {
			students[i].Rank = students[i-1].Rank
		} else {
			students[i].Rank = i + 1
		}
	}
}

func calculateStats(students []*Student) (max, min, avg, median float64) {
	scores := make([]float64, len(students))
	for i, s := range students {
		scores[i] = s.TotalScore
	}

	sort.Float64s(scores)
	min = scores[0]
	max = scores[len(scores)-1]

	var sum float64
	for _, s := range scores {
		sum += s
	}
	avg = sum / float64(len(scores))

	mid := len(scores) / 2
	if len(scores)%2 == 0 {
		median = (scores[mid-1] + scores[mid]) / 2.0
	} else {
		median = scores[mid]
	}

	return max, min, avg, median
}

func getFailingStudents(students []*Student, passLine float64) []*Student {
	var failing []*Student
	for _, s := range students {
		if s.TotalScore < passLine {
			failing = append(failing, s)
		}
	}
	sort.Slice(failing, func(i, j int) bool {
		return failing[i].TotalScore < failing[j].TotalScore
	})
	return failing
}

func printResults(students []*Student, subjects []string, config *WeightConfig, passLine float64) {
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println("                              学生成绩报表")
	fmt.Println(strings.Repeat("=", 80))

	fmt.Printf("权重配置: ")
	weightParts := make([]string, 0, len(config.Weights))
	for _, subject := range subjects {
		if w, ok := config.Weights[subject]; ok {
			weightParts = append(weightParts, fmt.Sprintf("%s:%.1f%%", subject, w*100))
		}
	}
	fmt.Println(strings.Join(weightParts, ", "))
	fmt.Printf("及格线: %.1f\n", passLine)
	fmt.Println(strings.Repeat("-", 80))

	header := fmt.Sprintf("%-8s", "排名")
	header += fmt.Sprintf("%-12s", "姓名")
	for _, subject := range subjects {
		header += fmt.Sprintf("%-10s", subject)
	}
	header += fmt.Sprintf("%-12s", "加权总分")
	fmt.Println(header)
	fmt.Println(strings.Repeat("-", 80))

	for _, student := range students {
		rankStr := fmt.Sprintf("%d", student.Rank)
		if student.Rank == 1 {
			rankStr += "🥇"
		} else if student.Rank == 2 {
			rankStr += "🥈"
		} else if student.Rank == 3 {
			rankStr += "🥉"
		}
		line := fmt.Sprintf("%-8s", rankStr)
		line += fmt.Sprintf("%-12s", student.Name)
		for _, subject := range subjects {
			if score, ok := student.Scores[subject]; ok {
				line += fmt.Sprintf("%-10.1f", score)
			} else {
				line += fmt.Sprintf("%-10s", "-")
			}
		}
		line += fmt.Sprintf("%-12.2f", student.TotalScore)
		fmt.Println(line)
	}

	fmt.Println(strings.Repeat("-", 80))

	max, min, avg, median := calculateStats(students)
	fmt.Println("\n班级统计:")
	fmt.Println(strings.Repeat("-", 40))
	fmt.Printf("%-15s %10.2f\n", "最高分:", max)
	fmt.Printf("%-15s %10.2f\n", "最低分:", min)
	fmt.Printf("%-15s %10.2f\n", "平均分:", avg)
	fmt.Printf("%-15s %10.2f\n", "中位数:", median)
	fmt.Println(strings.Repeat("-", 40))

	failing := getFailingStudents(students, passLine)
	fmt.Printf("\n不及格学生名单 (及格线: %.1f):\n", passLine)
	fmt.Println(strings.Repeat("-", 40))
	if len(failing) == 0 {
		fmt.Println("  太棒了！没有不及格的学生 🎉")
	} else {
		fmt.Printf("%-4s %-12s %-10s\n", "序号", "姓名", "加权总分")
		for i, s := range failing {
			fmt.Printf("%-4d %-12s %-10.2f\n", i+1, s.Name, s.TotalScore)
		}
		fmt.Printf("\n共 %d 名学生不及格，占比 %.1f%%\n", len(failing), float64(len(failing))/float64(len(students))*100)
	}

	fmt.Println(strings.Repeat("=", 80))
}

func main() {
	weightStr := flag.String("weight", "", "设置权重，格式: 科目1:权重1,科目2:权重2,... 例如: --weight 期中:0.3,期末:0.5,平时:0.2")
	passLine := flag.Float64("pass", 60.0, "设置及格线，默认为60分")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "成绩计算器 - 帮助老师快速计算学生成绩\n\n")
		fmt.Fprintf(os.Stderr, "用法:\n")
		fmt.Fprintf(os.Stderr, "  %s [选项] < 成绩文件\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  cat 成绩文件 | %s [选项]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "输入格式:\n")
		fmt.Fprintf(os.Stderr, "  每行: 姓名 成绩1 [成绩2 ...]，空格分隔\n\n")
		fmt.Fprintf(os.Stderr, "选项:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\n示例:\n")
		fmt.Fprintf(os.Stderr, "  1. 使用默认权重（平均分）:\n")
		fmt.Fprintf(os.Stderr, "     echo -e \"张三 85 90 88\\n李四 92 88 95\" | %s\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  2. 设置权重和及格线:\n")
		fmt.Fprintf(os.Stderr, "     echo -e \"张三 85 90 88\\n李四 92 88 95\" | %s --weight 期中:0.3,期末:0.5,平时:0.2 --pass 70\n\n", os.Args[0])
	}

	flag.Parse()

	config, err := parseWeight(*weightStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}

	if len(config.Weights) > 0 {
		var weightSum float64
		for _, w := range config.Weights {
			weightSum += w
		}
		if math.Abs(weightSum-1.0) > 0.01 {
			fmt.Fprintf(os.Stderr, "警告：权重之和为%.2f，不等于1\n", weightSum)
		}
	}

	if *passLine < 0 || *passLine > 100 {
		fmt.Fprintf(os.Stderr, "错误: 及格线应在0-100之间\n")
		os.Exit(1)
	}

	students, subjects, err := readInput(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}

	calculateTotal(students, config)
	calculateRank(students)
	printResults(students, subjects, config, *passLine)
}
