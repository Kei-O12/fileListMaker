package app

import (
	"fmt"

	"github.com/lxn/walk"
)

func walkConfirmOverwrite(owner walk.Form, outputPath string) bool {
	result := walk.MsgBox(
		owner,
		"上書き確認",
		fmt.Sprintf("%s は既に存在します。上書きしますか？", outputPath),
		walk.MsgBoxYesNo|walk.MsgBoxIconQuestion,
	)
	return result == walk.DlgCmdYes
}

func showCompleted(owner walk.Form, outputPath string) {
	walk.MsgBox(
		owner,
		"完了",
		fmt.Sprintf("出力しました:\n%s", outputPath),
		walk.MsgBoxOK|walk.MsgBoxIconInformation,
	)
}
