package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)
func validateRequiredDirectory(path string, label string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return fmt.Errorf("%sフォルダを指定してください。", label)
	}

	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("%sフォルダが見つかりません。", label)
	}
	if !info.IsDir() {
		return fmt.Errorf("%sにはフォルダを指定してください。", label)
	}
	return nil
}

func (s *State) export() error {
	inputDir := strings.TrimSpace(s.inputPathEdit.Text())
	outputDir := strings.TrimSpace(s.outputPathEdit.Text())

	formats := []string{"csv", "md"}
		idx := s.formatCombo.CurrentIndex()
		if idx < 0 || idx >= len(formats) {
			return errors.New("出力形式は csv または md を選択してください。")
		}
		format := formats[idx]

	if inputDir == "" {
		return errors.New("取得対象フォルダを指定してください。")
	}
	if outputDir == "" {
		return errors.New("出力先フォルダを指定してください。")
	}

	if err := validateDirectory(inputDir, "取得対象"); err != nil {
		return err
	}
	if err := validateDirectory(outputDir, "出力先"); err != nil {
		return err
	}

	items, err := collectItems(inputDir)
	if err != nil {
		return err
	}

	outputPath := filepath.Join(outputDir, outputFileName(format))
	if fileInfo, err := os.Stat(outputPath); err == nil {
		if fileInfo.IsDir() {
			return fmt.Errorf("出力先に同名のフォルダが存在します: %s", outputPath)
		}
		if !walkConfirmOverwrite(s.window, outputPath) {
			return nil
		}
	}

	content := buildOutput(items, format)
	if err := os.WriteFile(outputPath, []byte(content), 0o644); err != nil {
		return fmt.Errorf("ファイルを書き込めませんでした: %w", err)
	}

	showCompleted(s.window, outputPath)
	return nil
}