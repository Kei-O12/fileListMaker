package app

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

type item struct {
	Name string
}

func validateDirectory(path string, label string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%sフォルダが存在しません: %s", label, path)
		}
		return fmt.Errorf("%sフォルダを確認できませんでした: %w", label, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%sに指定されたパスはフォルダではありません: %s", label, path)
	}
	return nil
}

func collectItems(dir string) ([]item, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("フォルダの内容を取得できませんでした: %w", err)
	}

	items := make([]item, 0, len(entries))
	for _, entry := range entries {
		items = append(items, item{Name: entry.Name()})
	}

	sort.Slice(items, func(i, j int) bool {
		left := strings.ToLower(items[i].Name)
		right := strings.ToLower(items[j].Name)
		if left == right {
			return items[i].Name < items[j].Name
		}
		return left < right
	})

	return items, nil
}

func buildOutput(items []item, format string) string {
	lines := make([]string, 0, len(items))

	for _, entry := range items {
		switch format {
		case "md":
			lines = append(lines, "- "+entry.Name)
		case "csv":
			lines = append(lines, entry.Name)
		}
	}

	return strings.Join(lines, "\r\n")
}

func outputFileName(format string) string {
	if format == "md" {
		return "list.md"
	}
	return "list.csv"
}

func selectedFormat(index int) string {
	if index == 1 {
		return "md"
	}
	return "csv"
}
