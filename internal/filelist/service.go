package filelist

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Format string

const (
	FormatCSV Format = "csv"
	FormatMD  Format = "md"
)

type Entry struct {
	Name  string `json:"name"`
	IsDir bool   `json:"isDir"`
}

type ExportRequest struct {
	InputDir  string `json:"inputDir"`
	OutputDir string `json:"outputDir"`
	Format    Format `json:"format"`
}

type ExportPreview struct {
	OutputPath string `json:"outputPath"`
	Exists     bool   `json:"exists"`
}

type ExportResult struct {
	OutputPath string `json:"outputPath"`
	ItemCount  int    `json:"itemCount"`
}

func ValidateDirectory(path string, label string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return fmt.Errorf("%sを入力してください", label)
	}

	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%sが存在しません: %s", label, path)
		}
		return fmt.Errorf("%sを確認できませんでした: %w", label, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%sにはフォルダを指定してください: %s", label, path)
	}
	return nil
}

func NormalizeRequest(req ExportRequest) (ExportRequest, error) {
	req.InputDir = filepath.Clean(strings.TrimSpace(req.InputDir))
	req.OutputDir = filepath.Clean(strings.TrimSpace(req.OutputDir))
	req.Format = Format(strings.ToLower(strings.TrimSpace(string(req.Format))))

	if err := ValidateDirectory(req.InputDir, "入力元フォルダ"); err != nil {
		return ExportRequest{}, err
	}
	if err := ValidateDirectory(req.OutputDir, "出力先フォルダ"); err != nil {
		return ExportRequest{}, err
	}
	if _, err := OutputFilename(req.Format); err != nil {
		return ExportRequest{}, err
	}

	return req, nil
}

func ListEntries(dir string) ([]Entry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("入力元フォルダの内容を取得できませんでした: %w", err)
	}

	items := make([]Entry, 0, len(entries))
	for _, entry := range entries {
		items = append(items, Entry{
			Name:  entry.Name(),
			IsDir: entry.IsDir(),
		})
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

func BuildContent(entries []Entry, format Format) (string, error) {
	switch format {
	case FormatMD:
		lines := make([]string, 0, len(entries))
		for _, entry := range entries {
			lines = append(lines, "- "+entry.Name)
		}
		return strings.Join(lines, "\r\n"), nil
	case FormatCSV:
		var buffer bytes.Buffer
		writer := csv.NewWriter(&buffer)
		writer.UseCRLF = true

		for _, entry := range entries {
			if err := writer.Write([]string{entry.Name}); err != nil {
				return "", fmt.Errorf("CSV本文を生成できませんでした: %w", err)
			}
		}

		writer.Flush()
		if err := writer.Error(); err != nil {
			return "", fmt.Errorf("CSV本文を生成できませんでした: %w", err)
		}
		return strings.TrimSuffix(buffer.String(), "\r\n"), nil
	default:
		return "", fmt.Errorf("出力形式は csv または md を指定してください")
	}
}

func OutputFilename(format Format) (string, error) {
	switch format {
	case FormatMD:
		return "list.md", nil
	case FormatCSV:
		return "list.csv", nil
	default:
		return "", fmt.Errorf("出力形式は csv または md を指定してください")
	}
}

func PreviewOutput(req ExportRequest) (ExportPreview, error) {
	req, err := NormalizeRequest(req)
	if err != nil {
		return ExportPreview{}, err
	}

	filename, err := OutputFilename(req.Format)
	if err != nil {
		return ExportPreview{}, err
	}

	outputPath := filepath.Join(req.OutputDir, filename)
	info, statErr := os.Stat(outputPath)
	if statErr == nil && info.IsDir() {
		return ExportPreview{}, fmt.Errorf("出力先に同名のフォルダが存在します: %s", outputPath)
	}
	if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
		return ExportPreview{}, fmt.Errorf("出力先ファイルを確認できませんでした: %w", statErr)
	}

	return ExportPreview{
		OutputPath: outputPath,
		Exists:     statErr == nil,
	}, nil
}

func Export(req ExportRequest) (ExportResult, error) {
	req, err := NormalizeRequest(req)
	if err != nil {
		return ExportResult{}, err
	}

	preview, err := PreviewOutput(req)
	if err != nil {
		return ExportResult{}, err
	}

	entries, err := ListEntries(req.InputDir)
	if err != nil {
		return ExportResult{}, err
	}

	content, err := BuildContent(entries, req.Format)
	if err != nil {
		return ExportResult{}, err
	}

	if err := os.WriteFile(preview.OutputPath, []byte(content), 0o644); err != nil {
		return ExportResult{}, fmt.Errorf("出力ファイルを書き込めませんでした: %w", err)
	}

	return ExportResult{
		OutputPath: preview.OutputPath,
		ItemCount:  len(entries),
	}, nil
}
