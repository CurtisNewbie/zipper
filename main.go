package main

import (
	"path/filepath"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	w := a.NewWindow("Zipper — 加密压缩工具")
	w.Resize(fyne.NewSize(640, 460))
	w.SetFixedSize(true)

	// ── 状态栏 ──────────────────────────────────────────────────────────────
	statusLabel := widget.NewLabel("就绪")
	statusLabel.Wrapping = fyne.TextWrapWord

	setStatus := func(msg string) {
		fyne.Do(func() {
			statusLabel.SetText(msg)
		})
	}

	var mu sync.Mutex
	busy := false
	setBusy := func(b bool) {
		mu.Lock()
		busy = b
		mu.Unlock()
	}
	isBusy := func() bool {
		mu.Lock()
		defer mu.Unlock()
		return busy
	}

	// ── 压缩区域 ────────────────────────────────────────────────────────────

	compSrcEntry := widget.NewEntry()
	compSrcEntry.SetPlaceHolder("选择要压缩的文件夹…")

	compOutEntry := widget.NewEntry()
	compOutEntry.SetPlaceHolder("选择输出 zip 文件路径…")

	compPassEntry := widget.NewPasswordEntry()
	compPassEntry.SetPlaceHolder("输入密码")
	compPassEntry.SetText("1233211234567")

	var compBtn *widget.Button

	// 选择源文件夹
	compSrcBtn := widget.NewButtonWithIcon("选择文件夹", theme.FolderOpenIcon(), func() {
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil || uri == nil {
				return
			}
			path := uri.Path()
			compSrcEntry.SetText(path)
			if compOutEntry.Text == "" {
				compOutEntry.SetText(path + ".zip")
			}
		}, w)
	})

	// 选择输出 zip 文件
	compOutBtn := widget.NewButtonWithIcon("选择位置", theme.DocumentSaveIcon(), func() {
		dialog.ShowFileSave(func(uri fyne.URIWriteCloser, err error) {
			if err != nil || uri == nil {
				return
			}
			path := uri.URI().Path()
			uri.Close()
			if filepath.Ext(path) != ".zip" {
				path += ".zip"
			}
			compOutEntry.SetText(path)
		}, w)
	})

	// 压缩按钮
	compBtn = widget.NewButtonWithIcon("开始压缩", theme.ConfirmIcon(), func() {
		if isBusy() {
			return
		}
		src := compSrcEntry.Text
		out := compOutEntry.Text
		pass := compPassEntry.Text
		if src == "" || out == "" || pass == "" {
			dialog.ShowInformation("提示", "请填写源文件夹、输出路径和密码", w)
			return
		}
		setBusy(true)
		fyne.Do(func() {
			compBtn.Disable()
			statusLabel.SetText("压缩中，请稍候…")
		})
		go func() {
			err := CompressFolder(src, out, pass)
			setBusy(false)
			if err != nil {
				setStatus("压缩失败: " + err.Error())
				fyne.Do(func() {
					compBtn.Enable()
					dialog.ShowError(err, w)
				})
			} else {
				fyne.Do(func() {
					compBtn.Enable()
					statusLabel.SetText("压缩完成: " + out)
				})
			}
		}()
	})
	compBtn.Importance = widget.HighImportance

	// ── 整体布局 ────────────────────────────────────────────────────────────

	content := container.NewVBox(
		widget.NewCard("压缩 (Compress)", "", container.NewVBox(
			widget.NewLabel("源文件夹"),
			container.NewBorder(nil, nil, nil, compSrcBtn, compSrcEntry),
			widget.NewLabel("输出 zip 文件"),
			container.NewBorder(nil, nil, nil, compOutBtn, compOutEntry),
			widget.NewLabel("密码"),
			compPassEntry,
			compBtn,
		)),
		widget.NewSeparator(),
		container.NewBorder(nil, nil, widget.NewLabel("状态:"), nil, statusLabel),
	)

	w.SetContent(container.NewVScroll(content))
	w.ShowAndRun()
}
