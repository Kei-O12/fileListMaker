package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"filelistmaker/internal/filelist"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx context.Context
}

type FolderDialogRequest struct {
	Title       string `json:"title"`
	DefaultPath string `json:"defaultPath"`
}

type CreateListRequest struct {
	InputDir  string `json:"inputDir"`
	OutputDir string `json:"outputDir"`
	Format    string `json:"format"`
}

type CreateListResponse struct {
	Cancelled  bool   `json:"cancelled"`
	Message    string `json:"message"`
	OutputPath string `json:"outputPath"`
	ItemCount  int    `json:"itemCount"`
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) domReady(ctx context.Context) {
	runtime.WindowCenter(ctx)
}

func (a *App) BrowseFolder(req FolderDialogRequest) (string, error) {
	if a.ctx == nil {
		return "", errors.New("アプリケーションの初期化が完了していません")
	}

	selectedPath, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:                strings.TrimSpace(req.Title),
		DefaultDirectory:     strings.TrimSpace(req.DefaultPath),
		CanCreateDirectories: true,
	})
	if err != nil {
		return "", fmt.Errorf("フォルダ選択ダイアログを開けませんでした: %w", err)
	}

	return selectedPath, nil
}

func (a *App) CreateList(req CreateListRequest) (CreateListResponse, error) {
	if a.ctx == nil {
		return CreateListResponse{}, errors.New("アプリケーションの初期化が完了していません")
	}

	exportReq := filelist.ExportRequest{
		InputDir:  req.InputDir,
		OutputDir: req.OutputDir,
		Format:    filelist.Format(req.Format),
	}

	preview, err := filelist.PreviewOutput(exportReq)
	if err != nil {
		return CreateListResponse{}, err
	}

	if preview.Exists {
		result, dialogErr := runtime.MessageDialog(a.ctx, runtime.MessageDialogOptions{
			Type:          runtime.QuestionDialog,
			Title:         "上書き確認",
			Message:       fmt.Sprintf("%s は既に存在します。上書きしますか？", preview.OutputPath),
			Buttons:       []string{"Yes", "No"},
			DefaultButton: "No",
			CancelButton:  "No",
		})
		if dialogErr != nil {
			return CreateListResponse{}, fmt.Errorf("上書き確認ダイアログを表示できませんでした: %w", dialogErr)
		}
		if result != "Yes" {
			return CreateListResponse{
				Cancelled:  true,
				Message:    "上書きをキャンセルしました。",
				OutputPath: preview.OutputPath,
			}, nil
		}
	}

	exported, err := filelist.Export(exportReq)
	if err != nil {
		return CreateListResponse{}, err
	}

	return CreateListResponse{
		Message:    "リストを作成しました。",
		OutputPath: exported.OutputPath,
		ItemCount:  exported.ItemCount,
	}, nil
}
