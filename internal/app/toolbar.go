package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"

	"github.com/wangshi/scratchpad/internal/store"
)

var (
	iconChevronDown = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 12 12" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M3 4.5 6 7.5 9 4.5"/></svg>`))
	iconLink        = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M6.8 9.2a3 3 0 0 0 4.2 0l2-2a3 3 0 0 0-4.2-4.2l-1.1 1.1"/><path d="M9.2 6.8a3 3 0 0 0-4.2 0l-2 2a3 3 0 1 0 4.2 4.2l1.1-1.1"/></svg>`))
	iconImage       = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.45" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="2.5" width="12" height="11" rx="2"/><circle cx="5.7" cy="6" r="1.1"/><path d="M14 10.5 10.7 7.3 4.5 13.5"/></svg>`))
	iconInlineCode  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M5.5 4.5 2 8l3.5 3.5M10.5 4.5 14 8l-3.5 3.5"/></svg>`))
	iconCodeBlock   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M4.2 3.5 2.5 5.2l1.7 1.7M7.8 3.5 9.5 5.2 7.8 6.9"/><path d="M11.5 3.5h1a1.5 1.5 0 0 1 1.5 1.5v7.5a1.5 1.5 0 0 1-1.5 1.5h-8A1.5 1.5 0 0 1 3 12.5V9.5"/></svg>`))
	iconQuote       = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><path d="M2.5 4.5h3v3H4v1.5M7.5 4.5h3v3H9v1.5M2.5 12h11M12.5 6.5h1"/></svg>`))
	iconListMenu    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.45" stroke-linecap="round" stroke-linejoin="round"><rect x="2.2" y="3" width="3" height="3" rx="0.7"/><path d="M7.5 4.5h6.3M2.3 10.5l1.2 1.2 2.2-2.2M7.5 10.8h6.3"/></svg>`))
)

type toolbarPopup uint8

const (
	popupNone toolbarPopup = iota
	popupHeading
	popupInline
	popupLink
	popupList
)

func (a *scratchApp) toggleToolbar() {
	a.mu.Lock()
	a.toolbarOpen = !a.toolbarOpen
	if !a.toolbarOpen {
		a.toolbarPop = popupNone
		a.linkInput = ""
	}
	a.mu.Unlock()
	if a.win != nil {
		a.win.Invalidate()
	}
}

func (a *scratchApp) toggleToolbarPopup(p toolbarPopup) {
	a.mu.Lock()
	if a.toolbarPop == p {
		a.toolbarPop = popupNone
	} else {
		a.toolbarPop = p
		if p == popupLink {
			a.linkInput = ""
		}
	}
	a.mu.Unlock()
	if a.win != nil {
		a.win.Invalidate()
	}
}

func isImageExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif":
		return true
	}
	return false
}

// saveImageAsset writes image bytes to a unique file under <store.Dir>/assets/ and returns (destPath, relURL, decodedImage).
func (a *scratchApp) saveImageAsset(data []byte, ext string) (string, string, ui.ImageSource, error) {
	img, err := ui.DecodeImage(data)
	if err != nil {
		return "", "", nil, err
	}
	assetsDir := filepath.Join(a.store.Dir, "assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		return "", "", nil, err
	}
	ext = strings.ToLower(ext)
	if !isImageExt(ext) {
		ext = ".png"
	}
	f, err := os.CreateTemp(assetsDir, fmt.Sprintf("img-%d-*%s", time.Now().Unix(), ext))
	if err != nil {
		return "", "", nil, err
	}
	destPath := f.Name()
	if _, err := f.Write(data); err != nil {
		f.Close()
		_ = os.Remove(destPath)
		return "", "", nil, err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(destPath)
		return "", "", nil, err
	}
	relURL := filepath.ToSlash(filepath.Join("assets", filepath.Base(destPath)))
	return destPath, relURL, img, nil
}

// insertImageBytes saves image bytes into assets/ and inserts the attachment at the current caret/selection.
func (a *scratchApp) insertImageBytes(data []byte, name, ext string) bool {
	_, relURL, img, err := a.saveImageAsset(data, ext)
	if err != nil {
		return false
	}
	if strings.TrimSpace(name) == "" {
		name = filepath.Base(relURL)
	}
	a.doc.InsertAttachment(&richtext.Attachment{
		Image: img,
		Name:  name,
		URL:   relURL,
	})
	a.focusEditor = true
	a.checkDocEdited()
	if a.win != nil {
		a.win.Invalidate()
	}
	return true
}

// pasteImageFromClipboard inserts an image (or copied image files) from the system clipboard at the caret.
// Returns false when the clipboard holds no image so normal text paste proceeds untouched.
func (a *scratchApp) pasteImageFromClipboard() bool {
	if data := mygo.Clipboard.ReadImage(); len(data) > 0 {
		return a.insertImageBytes(data, "pasted-image.png", ".png")
	}
	if paths, err := mygo.Clipboard.ReadFiles(); err == nil && len(paths) > 0 {
		inserted := false
		for _, p := range paths {
			ext := filepath.Ext(p)
			if !isImageExt(ext) {
				continue
			}
			data, err := os.ReadFile(p)
			if err != nil || len(data) == 0 {
				continue
			}
			if a.insertImageBytes(data, filepath.Base(p), ext) {
				inserted = true
			}
		}
		return inserted
	}
	return false
}

func (a *scratchApp) insertImageViaDialog() {
	a.mu.Lock()
	originNote := a.activeNote
	originGen := a.gen
	a.mu.Unlock()

	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: a.win,
			Title:  "Insert Image",
			Filters: []mygo.FileFilter{
				{Name: "Images", Extensions: []string{"png", "jpg", "jpeg", "webp", "gif"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		src := paths[0]
		data, err := os.ReadFile(src)
		if err != nil {
			return
		}
		destPath, relURL, img, err := a.saveImageAsset(data, filepath.Ext(src))
		if err != nil {
			return
		}
		base := filepath.Base(src)
		if a.win != nil {
			a.win.Update(func() {
				a.mu.Lock()
				stillSame := a.activeNote == originNote && a.gen == originGen
				a.mu.Unlock()
				if !stillSame {
					_ = os.Remove(destPath)
					return
				}
				a.doc.InsertAttachment(&richtext.Attachment{
					Image: img,
					Name:  base,
					URL:   relURL,
				})
				a.focusEditor = true
				a.checkDocEdited()
			})
		}
	}()
}

func normalizeLinkURL(raw string) string {
	url := strings.TrimSpace(raw)
	if url == "" {
		return ""
	}
	if strings.HasPrefix(url, "#") ||
		strings.HasPrefix(url, "/") ||
		strings.HasPrefix(url, "./") ||
		strings.HasPrefix(url, "../") ||
		strings.Contains(url, "://") ||
		strings.HasPrefix(url, "mailto:") ||
		strings.HasPrefix(url, "tel:") {
		return url
	}
	return "https://" + url
}

func (a *scratchApp) applyLinkInput() {
	url := normalizeLinkURL(a.linkInput)
	a.mu.Lock()
	a.toolbarPop = popupNone
	a.linkInput = ""
	a.mu.Unlock()

	if url == "" {
		return
	}
	anchor, caret := a.doc.Selection()
	if anchor != caret {
		a.doc.SetLink(url)
	} else {
		a.doc.Insert(richtext.NewText(url).Format(0, len([]rune(url)), func(attr *richtext.Attributes) {
			attr.Link = url
		}))
	}
	a.focusEditor = true
	a.checkDocEdited()
	if a.win != nil {
		a.win.Invalidate()
	}
}

func (a *scratchApp) renderFooter(c *ui.Context, pal palette, capsuleBg, capsuleShadow ui.Color, charCount, doneTasks, totalTasks int) {
	a.mu.Lock()
	open := a.toolbarOpen
	pop := a.toolbarPop
	a.mu.Unlock()

	iconColor := pal.textMuted
	if c.Theme().Dark {
		iconColor = ui.RGBA(235, 235, 245, 0.72)
	} else {
		iconColor = ui.RGBA(0, 0, 0, 0.62)
	}
	divColor := pal.hairline

	ui.Row(c).
		FillWidth().
		Height(46).
		Padding(0, 14, 10, 14).
		Gap(8).
		AlignItems(ui.Center).
		Children(func() {
			if !open {
				ui.Box(c).Width(34)
				ui.Spacer(c)
				if totalTasks > 0 {
					ui.Textf(c, "%d characters  ·  %d/%d done", charCount, doneTasks, totalTasks).
						FontSize(12).
						TextColor(pal.textSubtle)
				} else {
					ui.Textf(c, "%d characters", charCount).
						FontSize(12).
						TextColor(pal.textSubtle)
				}
				ui.Spacer(c)
				tBtn := ui.Row(c).
					Width(34).
					Height(34).
					Radius(17).
					Border(1, pal.outerBorder).
					Shadow(0, 2, 10, 0, capsuleShadow).
					AlignItems(ui.Center).
					Justify(ui.Center).
					OnClick(func() {
						a.toggleToolbar()
					})
				applyTactile(tBtn, capsuleBg, pal.pillActiveBg).Children(func() {
					ui.Text(c, "T").
						FontSize(14).
						FontWeight(500).
						TextColor(pal.textPrimary)
				})
				return
			}

			// Expanded 1:1 Raycast Notes floating formatting pill bar + circular close button
			ui.Spacer(c)

			ui.Row(c).
				Key("fmt-toolbar").
				Height(36).
				Padding(0, 10).
				Gap(2).
				Radius(18).
				Background(capsuleBg).
				Border(1, pal.outerBorder).
				Shadow(0, 3, 12, 0, capsuleShadow).
				AlignItems(ui.Center).
				Transition(popoverTransition()).
				Children(func() {
					// H▾ (Headings)
					hBtn := ui.Row(c).
						Height(28).
						Padding(0, 7).
						Gap(3).
						Radius(8).
						AlignItems(ui.Center).
						OnClick(func() {
							a.toggleToolbarPopup(popupHeading)
						})
					if pop == popupHeading {
						hBtn = hBtn.Background(pal.pillActiveBg)
					}
					hBtn.Children(func() {
						ui.Text(c, "H").FontSize(14).FontWeight(550).TextColor(iconColor)
						ui.Icon(c, iconChevronDown).FontSize(10).TextColor(iconColor)
					})

					// I▾ (Inline formatting)
					iBtn := ui.Row(c).
						Height(28).
						Padding(0, 7).
						Gap(3).
						Radius(8).
						AlignItems(ui.Center).
						OnClick(func() {
							a.toggleToolbarPopup(popupInline)
						})
					if pop == popupInline {
						iBtn = iBtn.Background(pal.pillActiveBg)
					}
					iBtn.Children(func() {
						ui.Text(c, "I").FontSize(14).FontWeight(550).TextColor(iconColor)
						ui.Icon(c, iconChevronDown).FontSize(10).TextColor(iconColor)
					})

					// Link
					linkBtn := ui.Row(c).
						Width(28).
						Height(28).
						Radius(8).
						AlignItems(ui.Center).
						Justify(ui.Center).
						OnClick(func() {
							a.toggleToolbarPopup(popupLink)
						})
					if pop == popupLink {
						linkBtn = linkBtn.Background(pal.pillActiveBg)
					}
					linkBtn.Children(func() {
						ui.Icon(c, iconLink).FontSize(14).TextColor(iconColor)
					})

					// Image picker
					ui.Row(c).
						Width(28).
						Height(28).
						Radius(8).
						AlignItems(ui.Center).
						Justify(ui.Center).
						OnClick(func() {
							a.mu.Lock()
							a.toolbarPop = popupNone
							a.mu.Unlock()
							a.insertImageViaDialog()
						}).
						Children(func() {
							ui.Icon(c, iconImage).FontSize(14).TextColor(iconColor)
						})

					// Inline code
					ui.Row(c).
						Width(28).
						Height(28).
						Radius(8).
						AlignItems(ui.Center).
						Justify(ui.Center).
						OnClick(func() {
							a.doc.ToggleCode()
							a.focusEditor = true
							a.checkDocEdited()
						}).
						Children(func() {
							ui.Icon(c, iconInlineCode).FontSize(14).TextColor(iconColor)
						})

					// Divider
					ui.Box(c).Width(1).Height(16).Background(divColor)

					// Code block
					ui.Row(c).
						Width(28).
						Height(28).
						Radius(8).
						AlignItems(ui.Center).
						Justify(ui.Center).
						OnClick(func() {
							a.doc.ToggleCodeBlock()
							a.focusEditor = true
							a.checkDocEdited()
						}).
						Children(func() {
							ui.Icon(c, iconCodeBlock).FontSize(14).TextColor(iconColor)
						})

					// Quote
					ui.Row(c).
						Width(28).
						Height(28).
						Radius(8).
						AlignItems(ui.Center).
						Justify(ui.Center).
						OnClick(func() {
							a.doc.ToggleQuote()
							a.focusEditor = true
							a.checkDocEdited()
						}).
						Children(func() {
							ui.Icon(c, iconQuote).FontSize(14).TextColor(iconColor)
						})

					// Divider
					ui.Box(c).Width(1).Height(16).Background(divColor)

					// List▾ (Todo / Bullet / Numbered)
					lBtn := ui.Row(c).
						Height(28).
						Padding(0, 7).
						Gap(3).
						Radius(8).
						AlignItems(ui.Center).
						OnClick(func() {
							a.toggleToolbarPopup(popupList)
						})
					if pop == popupList {
						lBtn = lBtn.Background(pal.pillActiveBg)
					}
					lBtn.Children(func() {
						ui.Icon(c, iconListMenu).FontSize(14).TextColor(pal.textPrimary)
						ui.Icon(c, iconChevronDown).FontSize(10).TextColor(pal.textPrimary)
					})
				})

			// Circular close button (black circle with white × inside frosted ring, matching Raycast)
			closeCircleBg := ui.RGB(20, 20, 22)
			closeXColor := ui.RGB(255, 255, 255)
			if c.Theme().Dark {
				closeCircleBg = ui.RGB(235, 235, 240)
				closeXColor = ui.RGB(20, 20, 22)
			}
			closeBtn := ui.Row(c).
				Width(36).
				Height(36).
				Radius(18).
				Border(1, pal.outerBorder).
				Shadow(0, 3, 12, 0, capsuleShadow).
				AlignItems(ui.Center).
				Justify(ui.Center).
				OnClick(func() {
					a.toggleToolbar()
				})
			applyTactile(closeBtn, capsuleBg, pal.pillActiveBg).Children(func() {
				ui.Row(c).
					Width(18).
					Height(18).
					Radius(9).
					Background(closeCircleBg).
					AlignItems(ui.Center).
					Justify(ui.Center).
					Children(func() {
						ui.Icon(c, iconClose).FontSize(10).TextColor(closeXColor)
					})
			})
		})
}

func (a *scratchApp) renderToolbarPopupOverlay(c *ui.Context, pal palette) {
	a.mu.Lock()
	open := a.toolbarOpen
	pop := a.toolbarPop
	a.mu.Unlock()
	if !open || pop == popupNone {
		return
	}

	winW, winH := c.Size()
	menuBg := ui.RGBA(38, 38, 42, 0.96)
	if !c.Theme().Dark {
		menuBg = ui.RGBA(252, 252, 254, 0.97)
	}

	c.OnWindowShortcut(0, ui.KeyEscape, func() {
		a.mu.Lock()
		a.toolbarPop = popupNone
		a.mu.Unlock()
		if a.win != nil {
			a.win.Invalidate()
		}
	})

	type popItem struct {
		Badge    string
		Title    string
		Shortcut string
		Run      func()
	}

	if pop == popupLink {
		c.OnWindowShortcut(0, ui.KeyEnter, func() {
			a.applyLinkInput()
		})
		popW := float32(260)
		left := winW - popW - 60
		if left < 16 {
			left = 16
		}
		top := winH - 96
		ui.Overlay(c, func() {
			ui.Row(c).
				Key("fmt-pop-link").
				Absolute().
				Left(left).
				Top(top).
				Width(popW).
				Height(38).
				Padding(0, 10).
				Gap(8).
				Radius(11).
				Background(menuBg).
				Border(1, pal.outerBorder).
				Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, 0.24)).
				AlignItems(ui.Center).
				Transition(popoverTransition()).
				Children(func() {
					ui.TextInputBase(c, &a.linkInput).
						Grow(1).
						AutoFocus().
						FontSize(13).
						TextColor(pal.textPrimary).
						PlaceholderColor(pal.textSubtle).
						Placeholder("https://...").
						OnSubmit(func() {
							a.applyLinkInput()
						})
					ui.Row(c).
						Padding(4, 9).
						Radius(7).
						Background(pal.accentBg).
						OnClick(func() {
							a.applyLinkInput()
						}).
						Children(func() {
							ui.Text(c, "插入").FontSize(12).FontWeight(550).TextColor(pal.accent)
						})
				})
		})
		return
	}

	var items []popItem
	var leftOffset float32
	switch pop {
	case popupHeading:
		leftOffset = winW - 320
		items = []popItem{
			{"T", "正文", modShortcut("0"), func() { a.resetParagraphToBody() }},
			{"H1", "一级标题", modShortcut("1"), func() { a.doc.SetHeading(1) }},
			{"H2", "二级标题", modShortcut("2"), func() { a.doc.SetHeading(2) }},
			{"H3", "三级标题", modShortcut("3"), func() { a.doc.SetHeading(3) }},
		}
	case popupInline:
		leftOffset = winW - 280
		items = []popItem{
			{"B", "粗体", modShortcut("B"), func() { a.doc.ToggleBold() }},
			{"I", "斜体", modShortcut("I"), func() { a.doc.ToggleItalic() }},
			{"U", "下划线", modShortcut("U"), func() { a.doc.ToggleUnderline() }},
			{"S", "删除线", "~~", func() { a.doc.ToggleStrikethrough() }},
		}
	case popupList:
		leftOffset = winW - 220
		items = []popItem{
			{"☑", "待办清单", modShortcut("↵"), func() { a.doc.ToggleList(richtext.Tasks) }},
			{"•", "无序列表", "-", func() { a.doc.ToggleList(richtext.Bullets) }},
			{"1.", "有序列表", "1.", func() { a.doc.ToggleList(richtext.Numbers) }},
		}
	}

	popW := float32(172)
	extraH := float32(0)
	if pop == popupHeading {
		extraH = 38
	}
	popH := float32(len(items))*30 + 12 + extraH
	if leftOffset < 16 {
		leftOffset = 16
	}
	if leftOffset+popW > winW-14 {
		leftOffset = winW - popW - 14
	}
	top := winH - 52 - popH

	ui.Overlay(c, func() {
		ui.Column(c).
			Key(fmt.Sprintf("fmt-pop-%d", pop)).
			Absolute().
			Left(leftOffset).
			Top(top).
			Width(popW).
			Padding(6).
			Gap(2).
			Radius(12).
			Background(menuBg).
			Border(1, pal.outerBorder).
			Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, 0.24)).
			Transition(popoverTransition()).
			Children(func() {
				for _, it := range items {
					item := it
					ui.Row(c).
						FillWidth().
						Height(28).
						Padding(0, 8).
						Gap(8).
						Radius(7).
						AlignItems(ui.Center).
						OnClick(func() {
							item.Run()
							a.mu.Lock()
							a.toolbarPop = popupNone
							a.mu.Unlock()
							a.focusEditor = true
							a.checkDocEdited()
							if a.win != nil {
								a.win.Invalidate()
							}
						}).
						Children(func() {
							ui.Text(c, item.Badge).FontSize(11.5).FontWeight(600).TextColor(pal.textMuted)
							ui.Text(c, item.Title).FontSize(12.5).TextColor(pal.textPrimary)
							ui.Spacer(c)
							ui.Text(c, item.Shortcut).FontSize(10.5).TextColor(pal.textSubtle)
						})
				}

				if pop == popupHeading {
					a.mu.Lock()
					fs := a.fontSize
					a.mu.Unlock()
					if fs == 0 {
						fs = store.DefaultFontSize
					}
					ui.Box(c).FillWidth().Height(1).Background(pal.hairline)
					ui.Row(c).
						FillWidth().
						Height(30).
						Padding(2, 6, 0, 6).
						Gap(4).
						AlignItems(ui.Center).
						Children(func() {
							ui.Text(c, "字号").FontSize(11.5).TextColor(pal.textMuted)
							ui.Spacer(c)
							ui.Row(c).
								Width(24).
								Height(22).
								Radius(6).
								Background(pal.pillHoverBg).
								AlignItems(ui.Center).
								Justify(ui.Center).
								OnClick(func() {
									a.adjustFontSize(-1)
								}).
								Children(func() {
									ui.Text(c, "A-").FontSize(11).FontWeight(600).TextColor(pal.textPrimary)
								})
							ui.Row(c).
								Padding(2, 5).
								Radius(5).
								AlignItems(ui.Center).
								OnClick(func() {
									a.setFontSize(store.DefaultFontSize)
								}).
								Children(func() {
									ui.Textf(c, "%.0f", fs).FontSize(11.5).FontWeight(600).TextColor(pal.textPrimary)
								})
							ui.Row(c).
								Width(24).
								Height(22).
								Radius(6).
								Background(pal.pillHoverBg).
								AlignItems(ui.Center).
								Justify(ui.Center).
								OnClick(func() {
									a.adjustFontSize(1)
								}).
								Children(func() {
									ui.Text(c, "A+").FontSize(11).FontWeight(600).TextColor(pal.textPrimary)
								})
						})
				}
			})
	})
}
