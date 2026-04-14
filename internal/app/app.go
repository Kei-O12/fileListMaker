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
	exportButton   *walk.PushButton
}

func Run() error {
	state := &State{}

	mainFont := Font{
		Family:    "Meiryo UI",
		PointSize: 12,
	}

	if _, err := (MainWindow{
		AssignTo: &state.window,
		Title:    "File List Maker",
		Size:     Size{Width: 760, Height: 320},
		MinSize:  Size{Width: 760, Height: 320},
		
		Layout: VBox{
			Margins: Margins{Left: 18, Top: 18, Right: 18, Bottom: 18},
			Spacing: 14,
		},
		Children: []Widget{
			Label{
				Text: "指定したフォルダ直下のフォルダ名とファイル名を一覧化します。",
				Font: mainFont,
			},

			Composite{
				Layout: Grid{
					Columns: 3,
				},
				Children: []Widget{
					Label{
						Text: "入力元フォルダ",
						Font: mainFont,
					},
					LineEdit{
						AssignTo: &state.inputPathEdit,
						Font:     mainFont,
					},
					PushButton{
						Text: "参照...",
						Font: mainFont,
						OnClicked: func() {
							state.pickFolder(state.inputPathEdit, "取得対象フォルダを選択")
						},
					},

					Label{
						Text: "出力先フォルダ",
						Font: mainFont,
					},
					LineEdit{
						AssignTo: &state.outputPathEdit,
						Font:     mainFont,
					},
					PushButton{
						Text: "参照...",
						Font: mainFont,
						OnClicked: func() {
							state.pickFolder(state.outputPathEdit, "出力先フォルダを選択")
						},
					},

					Label{
						Text: "出力形式",
						Font: mainFont,
					},
					ComboBox{
						AssignTo:     &state.formatCombo,
						Model:        []string{"csv", "md"},
						CurrentIndex: 0,
						OnCurrentIndexChanged: func() {
							// 確認用
							// 必要なら一時的にメッセージで index を表示
						},
},
					HSpacer{},
				},
			},

			Composite{
				Layout: HBox{},
				Children: []Widget{
					HSpacer{},
					PushButton{
						AssignTo: &state.exportButton,
						Text:     "リストを作成",
						Font:     mainFont,
						OnClicked: func() {
							if err := state.export(); err != nil {
								showError(state.window, err)
							}
						},
					},
				},
			},
		},
	}).Run(); err != nil {
		return fmt.Errorf("GUI を起動できませんでした: %w", err)
	}

	return nil
}