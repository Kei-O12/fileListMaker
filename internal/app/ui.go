package app

import (
	"strings"

	"github.com/lxn/walk"
)

func (s *State) pickFolderAndUpdate(target *walk.LineEdit, title string) {
	dlg := new(walk.FileDialog)
	dlg.Title = title

	current := strings.TrimSpace(target.Text())
	if current != "" {
		dlg.InitialDirPath = current
	}

	ok, err := dlg.ShowBrowseFolder(s.window)
	if err != nil {
		showError(s.window, err)
		return
	}
	if ok {
		target.SetText(dlg.FilePath)
	}
}

func (s *State) pickFolder(target *walk.LineEdit, title string) {
	dlg := new(walk.FileDialog)
	dlg.Title = title

	ok, err := dlg.ShowBrowseFolder(s.window)
	if err != nil {
		showError(s.window, err)
		return
	}
	if !ok {
		return
	}

	target.SetText(dlg.FilePath)
}

func showError(owner walk.Form, err error) {
	if err == nil {
		return
	}
	walk.MsgBox(owner, "エラー", err.Error(), walk.MsgBoxOK|walk.MsgBoxIconError)
}
