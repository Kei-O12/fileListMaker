package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (s *State) export() error {
	inputDir := strings.TrimSpace(s.inputPathEdit.Text())
	outputDir := strings.TrimSpace(s.outputPathEdit.Text())
	format := selectedFormat(s.formatCombo.CurrentIndex())

	if inputDir == "" {
		return errors.New("取得対象フォルダを指定してください。")
	}
	if outputDir == "" {
		return errors.New("出力先フォルダを指定してください。")
	}
	if format != "csv" && format != "md" {
		return errors.New("出力形式は csv または md を選択してください。")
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
		result := walkConfirmOverwrite(s.window, outputPath)
		if !result {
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
