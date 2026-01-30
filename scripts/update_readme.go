package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type topic struct {
	name   string
	easy   int
	medium int
	hard   int
}

func countFiles(dir string) int {
	count := 0
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && strings.HasSuffix(path, ".go") {
			count++
		}
		return nil
	})
	return count
}

func findTopics(baseDir string) []topic {
	var topics []topic

	entries, err := os.ReadDir(baseDir)
	if err != nil {
		return topics
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		name := entry.Name()
		// Skip scripts and hidden folders
		if name == "scripts" || strings.HasPrefix(name, ".") {
			continue
		}

		topicPath := filepath.Join(baseDir, name)

		// Check if it has easy/medium/hard subfolders
		hasStructure := false
		for _, diff := range []string{"easy", "medium", "hard"} {
			if info, err := os.Stat(filepath.Join(topicPath, diff)); err == nil && info.IsDir() {
				hasStructure = true
				break
			}
		}

		if hasStructure {
			t := topic{
				name:   name,
				easy:   countFiles(filepath.Join(topicPath, "easy")),
				medium: countFiles(filepath.Join(topicPath, "medium")),
				hard:   countFiles(filepath.Join(topicPath, "hard")),
			}
			topics = append(topics, t)
		}
	}

	sort.Slice(topics, func(i, j int) bool {
		return topics[i].name < topics[j].name
	})

	return topics
}

func main() {
	updateReadme()
}

func updateReadme() {
	topics := findTopics("..")

	totalEasy := 0
	totalMedium := 0
	totalHard := 0

	// Build topic rows
	topicRows := ""
	structureRows := ""

	for _, t := range topics {
		total := t.easy + t.medium + t.hard
		totalEasy += t.easy
		totalMedium += t.medium
		totalHard += t.hard

		if total > 0 {
			topicRows += fmt.Sprintf("| %s | %d | %d | %d | **%d** |\n", t.name, t.easy, t.medium, t.hard, total)
		}
		structureRows += fmt.Sprintf("├── %s/\n│   ├── easy/\n│   ├── medium/\n│   └── hard/\n", t.name)
	}

	if topicRows == "" {
		topicRows = "| *No questions yet* | - | - | - | - |\n"
	}

	totalAll := totalEasy + totalMedium + totalHard

	readme := fmt.Sprintf(`# 🚀 DSA Practice

> Data Structures & Algorithms practice in Go

## 📊 Progress

| Difficulty | Count |
|------------|-------|
| 🟢 Easy    | %d     |
| 🟡 Medium  | %d     |
| 🔴 Hard    | %d     |
| **Total**  | **%d** |

## 📁 Topic Breakdown

| Topic | Easy | Medium | Hard | Total |
|-------|------|--------|------|-------|
%s
## 📂 Structure

`+"```"+`
DSA/
├── README.md
├── template.go
├── scripts/
│   └── update_readme.go
%s`+"```"+`

## 🛠️ Usage

**Add new question:**
`+"```bash"+`
cp template.go stacks/easy/new_question.go
`+"```"+`

**Run solution:**
`+"```bash"+`
go run stacks/easy/new_question.go
`+"```"+`

**Update README:**
`+"```bash"+`
cd scripts && go run update_readme.go
`+"```"+`
`, totalEasy, totalMedium, totalHard, totalAll, topicRows, structureRows)

	os.WriteFile("../README.md", []byte(readme), 0644)
	fmt.Printf("✅ README updated: %d easy, %d medium, %d hard (%d total)\n", totalEasy, totalMedium, totalHard, totalAll)

	for _, t := range topics {
		total := t.easy + t.medium + t.hard
		if total > 0 {
			fmt.Printf("   📁 %s: %d easy, %d medium, %d hard\n", t.name, t.easy, t.medium, t.hard)
		}
	}
}
