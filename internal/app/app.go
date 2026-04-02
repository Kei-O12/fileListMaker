package app

import (
	"fmt"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

type State struct {
	window         *walk.MainWindow
	inputPathEdit  *walk.LineEdit
	outputPathEdit *walk.LineEdit
	formatCombo    *walk.ComboBox
}

func Run() error {
	state := &State{}

	if _, err := (MainWindow{
		AssignTo: &state.window,
		Title:    "File List Maker",
		MinSize:  Size{Width: 560, Height: 220},
		Layout:   VBox{},
		Children: []Widget{
			Composite{
				Layout: Grid{Columns: 3},
				Children: []Widget{
					Label{Text: "A: 取得対象フォルダパス"},
					LineEdit{
						AssignTo: &state.inputPathEdit,
						ReadOnly: true,
					},
					PushButton{
						Text: "参照...",
						OnClicked: func() {
							state.pickFolder(state.inputPathEdit, "取得対象フォルダを選択")
						},
					},
					Label{Text: "B: 出力先フォルダパス"},
					LineEdit{
						AssignTo: &state.outputPathEdit,
						ReadOnly: true,
					},
					PushButton{
						Text: "参照...",
						OnClicked: func() {
							state.pickFolder(state.outputPathEdit, "出力先フォルダを選択")
						},
					},
					Label{Text: "C: 出力形式選択"},
					ComboBox{
						AssignTo:     &state.formatCombo,
						Model:        []string{"csv", "md"},
						CurrentIndex: 0,
					},
					HSpacer{},
				},
			},
			VSpacer{},
			PushButton{
				Text: "D: 出力",
				OnClicked: func() {
					if err := state.export(); err != nil {
						showError(state.window, err)
					}
				},
			},
		},
	}).Run(); err != nil {
		return fmt.Errorf("GUI を起動できませんでした: %w", err)
	}

	return nil
}
