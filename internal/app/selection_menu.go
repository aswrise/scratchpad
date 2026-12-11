package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
)

type selMenuView uint8

const (
	selViewMain selMenuView = iota
	selViewColor
	selViewBlock
	selViewLink
)

type colorSwatch struct {
	key        string
	label      string
	lightText  ui.Color
	darkText   ui.Color
	lightBg    ui.Color
	darkBg     ui.Color
	lightBgBdr ui.Color
	darkBgBdr  ui.Color
}

type recentSwatch struct {
	isBg bool
	key  string
}

var notionSwatches = []colorSwatch{
	{
		key: "default", label: "默认",
		lightText: ui.Color{}, darkText: ui.Color{},
		lightBg: ui.Color{}, darkBg: ui.Color{},
		lightBgBdr: ui.RGBA(0, 0, 0, 0.14), darkBgBdr: ui.RGBA(255, 255, 255, 0.18),
	},
	{
		key: "gray", label: "灰色",
		lightText: ui.Hex("#787774"), darkText: ui.Hex("#9B9B9B"),
		lightBg: ui.Hex("#F1F1EF"), darkBg: ui.Hex("#2F2F2F"),
		lightBgBdr: ui.Hex("#DFDFDC"), darkBgBdr: ui.Hex("#474747"),
	},
	{
		key: "brown", label: "棕色",
		lightText: ui.Hex("#9F6B53"), darkText: ui.Hex("#BA856F"),
		lightBg: ui.Hex("#F4EEEE"), darkBg: ui.Hex("#4A3228"),
		lightBgBdr: ui.Hex("#E3D6D3"), darkBgBdr: ui.Hex("#67483B"),
	},
	{
		key: "orange", label: "橙色",
		lightText: ui.Hex("#D9730D"), darkText: ui.Hex("#C77D48"),
		lightBg: ui.Hex("#FBECDD"), darkBg: ui.Hex("#5C3B23"),
		lightBgBdr: ui.Hex("#F0D3B7"), darkBgBdr: ui.Hex("#7E5233"),
	},
	{
		key: "yellow", label: "黄色",
		lightText: ui.Hex("#CB912F"), darkText: ui.Hex("#CA9849"),
		lightBg: ui.Hex("#FBF3DB"), darkBg: ui.Hex("#564328"),
		lightBgBdr: ui.Hex("#EDDDA9"), darkBgBdr: ui.Hex("#7A5F38"),
	},
	{
		key: "green", label: "绿色",
		lightText: ui.Hex("#448361"), darkText: ui.Hex("#529E72"),
		lightBg: ui.Hex("#EDF3EC"), darkBg: ui.Hex("#243D30"),
		lightBgBdr: ui.Hex("#CDE0CC"), darkBgBdr: ui.Hex("#365B48"),
	},
	{
		key: "blue", label: "蓝色",
		lightText: ui.Hex("#337EA9"), darkText: ui.Hex("#5E87C9"),
		lightBg: ui.Hex("#E7F3F8"), darkBg: ui.Hex("#143A4E"),
		lightBgBdr: ui.Hex("#C3DFEE"), darkBgBdr: ui.Hex("#255873"),
	},
	{
		key: "purple", label: "紫色",
		lightText: ui.Hex("#9065B0"), darkText: ui.Hex("#9D68D3"),
		lightBg: ui.Hex("#F4F0F7"), darkBg: ui.Hex("#3C2D49"),
		lightBgBdr: ui.Hex("#DECFF0"), darkBgBdr: ui.Hex("#5A426E"),
	},
	{
		key: "pink", label: "粉色",
		lightText: ui.Hex("#C14C8A"), darkText: ui.Hex("#D15796"),
		lightBg: ui.Hex("#FAF1F5"), darkBg: ui.Hex("#4E2C3C"),
		lightBgBdr: ui.Hex("#EDD0DF"), darkBgBdr: ui.Hex("#724158"),
	},
	{
		key: "red", label: "红色",
		lightText: ui.Hex("#D44C47"), darkText: ui.Hex("#DF5452"),
		lightBg: ui.Hex("#FDEBEC"), darkBg: ui.Hex("#522E2A"),
		lightBgBdr: ui.Hex("#F4CBCD"), darkBgBdr: ui.Hex("#78433E"),
	},
}

var (
	iconChevronRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 12 12" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M4.5 2.5 8 6l-3.5 3.5"/></svg>`))
	iconChevronLeft  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 12 12" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M7.5 2.5 4 6l3.5 3.5"/></svg>`))
	iconClearFormat  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.45" stroke-linecap="round" stroke-linejoin="round"><path d="M2.5 3.5h8M6.5 3.5l-1.8 9M10.5 9.5l3.5 3.5M14 9.5l-3.5 3.5"/></svg>`))
)

func (s colorSwatch) textColor(dark bool) ui.Color {
	if dark {
		return s.darkText
	}
	return s.lightText
}

func (s colorSwatch) bgColor(dark bool) ui.Color {
	if dark {
		return s.darkBg
	}
	return s.lightBg
}

func (s colorSwatch) bgBorder(dark bool) ui.Color {
	if dark {
		return s.darkBgBdr
	}
	return s.lightBgBdr
}

func colorApproxEqual(a, b ui.Color) bool {
	if a.A == 0 && b.A == 0 {
		return true
	}
	if (a.A == 0) != (b.A == 0) {
		return false
	}
	return a.R == b.R && a.G == b.G && a.B == b.B
}

func findSwatchByKey(key string) (colorSwatch, bool) {
	for _, sw := range notionSwatches {
		if sw.key == key {
			return sw, true
		}
	}
	return colorSwatch{}, false
}

func (a *scratchApp) selectionRange() (from, to int, ok bool) {
	anchor, caret := a.doc.Selection()
	if anchor == caret {
		return 0, 0, false
	}
	if anchor > caret {
		return caret, anchor, true
	}
	return anchor, caret, true
}

func (a *scratchApp) selectionAttributes() richtext.Attributes {
	from, to, ok := a.selectionRange()
	if !ok {
		return richtext.Attributes{}
	}
	txt := a.doc.Text()
	// Inspect the first run intersecting [from, to)
	offset := 0
	for _, para := range txt.Paragraphs() {
		for _, r := range para.Runs {
			rLen := len([]rune(r.Text))
			if offset+rLen > from && offset < to {
				return r.Attributes
			}
			offset += rLen
		}
		offset++ // paragraph break
	}
	return richtext.Attributes{}
}

func (a *scratchApp) applySelectionTextColor(col ui.Color, key string) {
	from, to, ok := a.selectionRange()
	if !ok {
		return
	}
	a.doc.Edit(func(e *richtext.Edit) {
		e.Format(from, to, func(attr *richtext.Attributes) {
			attr.Color = col
		})
	})
	if key != "" && key != "default" {
		a.recentSwatch = recentSwatch{isBg: false, key: key}
	}
	a.checkDocEdited()
	if a.win != nil {
		a.win.Invalidate()
	}
}

func (a *scratchApp) applySelectionBackground(col ui.Color, key string) {
	from, to, ok := a.selectionRange()
	if !ok {
		return
	}
	a.doc.Edit(func(e *richtext.Edit) {
		e.Format(from, to, func(attr *richtext.Attributes) {
			attr.Background = col
		})
	})
	if key != "" && key != "default" {
		a.recentSwatch = recentSwatch{isBg: true, key: key}
	}
	a.checkDocEdited()
	if a.win != nil {
		a.win.Invalidate()
	}
}

func (a *scratchApp) clearSelectionFormatting() {
	from, to, ok := a.selectionRange()
	if !ok {
		return
	}
	a.doc.Edit(func(e *richtext.Edit) {
		e.Format(from, to, func(attr *richtext.Attributes) {
			attr.Weight = 0
			attr.Italic = false
			attr.Underline = false
			attr.Strikethrough = false
			attr.Code = false
			attr.Color = ui.Color{}
			attr.Background = ui.Color{}
			attr.Link = ""
		})
	})
	a.checkDocEdited()
	if a.win != nil {
		a.win.Invalidate()
	}
}

func (a *scratchApp) currentBlockLabel() string {
	_, caret := a.doc.Selection()
	st := a.doc.Text().ParagraphStyleAt(caret)
	switch {
	case st.Heading == 1:
		return "一级标题"
	case st.Heading == 2:
		return "二级标题"
	case st.Heading == 3:
		return "三级标题"
	case st.List == richtext.Tasks:
		return "待办清单"
	case st.List == richtext.Bullets:
		return "无序列表"
	case st.List == richtext.Numbers:
		return "有序列表"
	case st.Quote:
		return "引用块"
	case st.CodeBlock:
		return "代码块"
	default:
		return "普通文本"
	}
}

func (a *scratchApp) syncSelectionMenuState() bool {
	anchor, caret := a.doc.Selection()
	if anchor == caret {
		if a.selMenuOpen || a.selMenuDismissed || a.selLastAnchor != anchor || a.selLastCaret != caret {
			a.selMenuOpen = false
			a.selMenuDismissed = false
			a.selMenuView = selViewMain
			a.selLastAnchor = anchor
			a.selLastCaret = caret
			if a.selTimer != nil {
				a.selTimer.Stop()
				a.selTimer = nil
			}
		}
		return false
	}

	if anchor != a.selLastAnchor || caret != a.selLastCaret {
		a.selLastAnchor = anchor
		a.selLastCaret = caret
		a.selMenuDismissed = false
		a.selChangedAt = time.Now()
		if !a.selMenuOpen {
			if a.selTimer != nil {
				a.selTimer.Stop()
			}
			a.selTimer = time.AfterFunc(170*time.Millisecond, func() {
				if a.win != nil {
					a.win.Invalidate()
				}
			})
		}
	}

	if a.selMenuDismissed {
		return false
	}
	if !a.selMenuOpen && time.Since(a.selChangedAt) < 155*time.Millisecond {
		return false
	}
	a.selMenuOpen = true
	return true
}

func (a *scratchApp) dismissSelectionMenu() {
	a.selMenuOpen = false
	a.selMenuDismissed = true
	a.selMenuView = selViewMain
	if a.selTimer != nil {
		a.selTimer.Stop()
		a.selTimer = nil
	}
	if a.win != nil {
		a.win.Invalidate()
	}
}

func (a *scratchApp) renderSelectionMenuOverlay(c *ui.Context, pal palette, edRect ui.Rect) {
	if !a.syncSelectionMenuState() {
		return
	}
	dark := c.Theme().Dark
	winW, winH := c.Size()

	var cardW, estH float32
	switch a.selMenuView {
	case selViewColor:
		cardW = 228
		estH = 278
		if a.recentSwatch.key != "" {
			estH += 58
		}
	case selViewBlock:
		cardW = 204
		estH = 312
	case selViewLink:
		cardW = 236
		estH = 112
	default:
		cardW = 224
		estH = 122
	}

	// Position above the selection caret; flip below if near the top bar.
	x := float32(20)
	y := float32(60)
	if r, ok := a.doc.CaretRect(); ok {
		x = edRect.X + r.X - cardW/2
		aboveY := edRect.Y + r.Y - estH - 10
		belowY := edRect.Y + r.Y + r.H + 10
		if aboveY >= 46 {
			y = aboveY
		} else if belowY+estH <= winH-10 {
			y = belowY
		} else {
			y = winH - estH - 10
		}
	}
	if x < 10 {
		x = 10
	}
	if x+cardW > winW-10 {
		x = winW - cardW - 10
	}
	if y < 46 {
		y = 46
	}
	if y+estH > winH-10 {
		y = winH - estH - 10
	}

	panelBg := ui.RGB(255, 255, 255)
	panelShadow := ui.RGBA(0, 0, 0, 0.16)
	if dark {
		panelBg = ui.RGB(36, 36, 40)
		panelShadow = ui.RGBA(0, 0, 0, 0.48)
	}

	ui.Column(c).
		Key("sel-floating-menu").
		Absolute().
		Left(x).
		Top(y).
		Width(cardW).
		Padding(8).
		Gap(4).
		Radius(12).
		Background(panelBg).
		Border(1, pal.outerBorder).
		Shadow(0, 8, 26, 0, panelShadow).
		Transition(popoverTransition()).
		Children(func() {
			switch a.selMenuView {
			case selViewColor:
				a.renderSelColorPicker(c, pal, dark)
			case selViewBlock:
				a.renderSelBlockPicker(c, pal)
			case selViewLink:
				a.renderSelLinkEditor(c, pal)
			default:
				a.renderSelMainCard(c, pal, dark)
			}
		})
}

func (a *scratchApp) renderSelMainCard(c *ui.Context, pal palette, dark bool) {
	attrs := a.selectionAttributes()

	// Row 1: T <Block Type> >
	blockRow := ui.Row(c).
		FillWidth().
		Height(32).
		Padding(0, 8).
		Gap(8).
		Radius(7).
		AlignItems(ui.Center).
		OnClick(func() {
			a.selMenuView = selViewBlock
			if a.win != nil {
				a.win.Invalidate()
			}
		})
	applyTactile(blockRow, ui.RGBA(0, 0, 0, 0), pal.pillHoverBg).
		Children(func() {
			ui.Text(c, "T").FontSize(14).FontWeight(500).TextColor(pal.textMuted)
			ui.Text(c, a.currentBlockLabel()).FontSize(13).FontWeight(500).TextColor(pal.textPrimary)
			ui.Spacer(c)
			ui.Icon(c, iconChevronRight).FontSize(11).TextColor(pal.textMuted)
		})

	ui.Box(c).FillWidth().Height(1).Background(pal.outerBorder)

	btnBg := func(active bool) ui.Color {
		if active {
			return pal.pillActiveBg
		}
		return ui.RGBA(0, 0, 0, 0)
	}
	btnColor := func(active bool) ui.Color {
		if active {
			return pal.accent
		}
		return pal.textPrimary
	}

	// Row 2: [A] (color/bg), B, I, U, Tx
	ui.Row(c).
		FillWidth().
		Height(34).
		Gap(4).
		AlignItems(ui.Center).
		Children(func() {
			// [A] Color & highlight trigger with live preview of current selection color/bg
			aTextCol := pal.textPrimary
			if attrs.Color.A > 0 {
				aTextCol = attrs.Color
			}
			aBgCol := ui.RGBA(0, 0, 0, 0)
			if attrs.Background.A > 0 {
				aBgCol = attrs.Background
			}
			aBdr := pal.outerBorder
			if attrs.Color.A > 0 {
				aBdr = attrs.Color.Alpha(0.45)
			}
			colorBtn := ui.Row(c).
				Width(38).
				Height(30).
				Radius(7).
				Border(1, aBdr).
				AlignItems(ui.Center).
				Justify(ui.Center).
				OnClick(func() {
					a.selMenuView = selViewColor
					if a.win != nil {
						a.win.Invalidate()
					}
				})
			applyTactile(colorBtn, aBgCol, pal.pillHoverBg).
				Children(func() {
					ui.Text(c, "A").FontSize(14).FontWeight(650).TextColor(aTextCol)
				})

			// B (Bold)
			bBtn := ui.Row(c).
				Width(38).Height(30).Radius(7).
				AlignItems(ui.Center).Justify(ui.Center).
				OnClick(func() {
					a.doc.ToggleBold()
					a.checkDocEdited()
				})
			applyTactile(bBtn, btnBg(attrs.Bold()), pal.pillHoverBg).
				Children(func() {
					ui.Text(c, "B").FontSize(14).FontWeight(700).TextColor(btnColor(attrs.Bold()))
				})

			// I (Italic)
			iBtn := ui.Row(c).
				Width(38).Height(30).Radius(7).
				AlignItems(ui.Center).Justify(ui.Center).
				OnClick(func() {
					a.doc.ToggleItalic()
					a.checkDocEdited()
				})
			applyTactile(iBtn, btnBg(attrs.Italic), pal.pillHoverBg).
				Children(func() {
					ui.Text(c, "I").FontSize(14).Italic().FontWeight(500).TextColor(btnColor(attrs.Italic))
				})

			// U (Underline)
			uBtn := ui.Row(c).
				Width(38).Height(30).Radius(7).
				AlignItems(ui.Center).Justify(ui.Center).
				OnClick(func() {
					a.doc.ToggleUnderline()
					a.checkDocEdited()
				})
			applyTactile(uBtn, btnBg(attrs.Underline), pal.pillHoverBg).
				Children(func() {
					ui.Text(c, "U").FontSize(14).Underline().FontWeight(500).TextColor(btnColor(attrs.Underline))
				})

			// Tx (Clear formatting)
			clrBtn := ui.Row(c).
				Width(38).Height(30).Radius(7).
				AlignItems(ui.Center).Justify(ui.Center).
				OnClick(func() {
					a.clearSelectionFormatting()
				})
			applyTactile(clrBtn, ui.RGBA(0, 0, 0, 0), pal.pillHoverBg).
				Children(func() {
					ui.Icon(c, iconClearFormat).FontSize(14).TextColor(pal.textMuted)
				})
		})

	// Row 3: Link, Strikethrough, Inline Code
	ui.Row(c).
		FillWidth().
		Height(34).
		Gap(4).
		AlignItems(ui.Center).
		Children(func() {
			linkBtn := ui.Row(c).
				Width(38).Height(30).Radius(7).
				AlignItems(ui.Center).Justify(ui.Center).
				OnClick(func() {
					a.selLinkInput = attrs.Link
					a.selMenuView = selViewLink
					if a.win != nil {
						a.win.Invalidate()
					}
				})
			applyTactile(linkBtn, btnBg(attrs.Link != ""), pal.pillHoverBg).
				Children(func() {
					ui.Icon(c, iconLink).FontSize(14).TextColor(btnColor(attrs.Link != ""))
				})

			sBtn := ui.Row(c).
				Width(38).Height(30).Radius(7).
				AlignItems(ui.Center).Justify(ui.Center).
				OnClick(func() {
					a.doc.ToggleStrikethrough()
					a.checkDocEdited()
				})
			applyTactile(sBtn, btnBg(attrs.Strikethrough), pal.pillHoverBg).
				Children(func() {
					ui.Text(c, "S").FontSize(14).Strikethrough().FontWeight(500).TextColor(btnColor(attrs.Strikethrough))
				})

			codeBtn := ui.Row(c).
				Width(38).Height(30).Radius(7).
				AlignItems(ui.Center).Justify(ui.Center).
				OnClick(func() {
					a.doc.ToggleCode()
					a.checkDocEdited()
				})
			applyTactile(codeBtn, btnBg(attrs.Code), pal.pillHoverBg).
				Children(func() {
					ui.Icon(c, iconInlineCode).FontSize(14).TextColor(btnColor(attrs.Code))
				})
		})

	_ = dark
}

func (a *scratchApp) renderSelSubHeader(c *ui.Context, pal palette, title string) {
	backRow := ui.Row(c).
		FillWidth().
		Height(28).
		Padding(0, 4).
		Gap(4).
		Radius(6).
		AlignItems(ui.Center).
		OnClick(func() {
			a.selMenuView = selViewMain
			if a.win != nil {
				a.win.Invalidate()
			}
		})
	applyTactile(backRow, ui.RGBA(0, 0, 0, 0), pal.pillHoverBg).
		Children(func() {
			ui.Icon(c, iconChevronLeft).FontSize(11).TextColor(pal.textMuted)
			ui.Text(c, title).FontSize(12.5).FontWeight(550).TextColor(pal.textPrimary)
		})
	ui.Box(c).FillWidth().Height(1).Background(pal.outerBorder)
}

func (a *scratchApp) renderSelColorPicker(c *ui.Context, pal palette, dark bool) {
	a.renderSelSubHeader(c, pal, "颜色与高亮")
	attrs := a.selectionAttributes()

	// Recent swatch
	if sw, ok := findSwatchByKey(a.recentSwatch.key); ok {
		ui.Text(c, "最近使用").FontSize(11).FontWeight(500).TextColor(pal.textMuted).Padding(4, 4, 2, 4)
		ui.Row(c).Padding(0, 4, 4, 4).Children(func() {
			if a.recentSwatch.isBg {
				bg := sw.bgColor(dark)
				bdr := sw.bgBorder(dark)
				tile := ui.Box(c).
					Width(36).Height(36).Radius(8).
					Border(1.2, bdr).
					OnClick(func() {
						a.applySelectionBackground(bg, sw.key)
					})
				applyTactile(tile, bg, bg)
			} else {
				tc := sw.textColor(dark)
				tile := ui.Row(c).
					Width(36).Height(36).Radius(8).
					Border(1.2, tc.Alpha(0.32)).
					AlignItems(ui.Center).Justify(ui.Center).
					OnClick(func() {
						a.applySelectionTextColor(tc, sw.key)
					})
				applyTactile(tile, ui.RGBA(0, 0, 0, 0), pal.pillHoverBg).
					Children(func() {
						ui.Text(c, "A").FontSize(15).FontWeight(600).TextColor(tc)
					})
			}
		})
	}

	// Text color 2x5 grid
	ui.Text(c, "文本颜色").FontSize(11).FontWeight(500).TextColor(pal.textMuted).Padding(4, 4, 2, 4)
	for row := 0; row < 2; row++ {
		ui.Row(c).Padding(2, 4).Gap(6).Children(func() {
			for col := 0; col < 5; col++ {
				sw := notionSwatches[row*5+col]
				tc := sw.textColor(dark)
				displayText := tc
				if sw.key == "default" {
					displayText = pal.textPrimary
				}
				active := colorApproxEqual(attrs.Color, tc)
				bdrW := float32(1.1)
				bdrCol := displayText.Alpha(0.26)
				if sw.key == "default" {
					bdrCol = sw.bgBorder(dark)
				}
				if active {
					bdrW = 2.0
					bdrCol = pal.textPrimary
				}
				tile := ui.Row(c).
					Width(36).Height(36).Radius(8).
					Border(bdrW, bdrCol).
					AlignItems(ui.Center).Justify(ui.Center).
					OnClick(func() {
						a.applySelectionTextColor(tc, sw.key)
					})
				applyTactile(tile, ui.RGBA(0, 0, 0, 0), pal.pillHoverBg).
					Children(func() {
						ui.Text(c, "A").FontSize(15).FontWeight(600).TextColor(displayText)
					})
			}
		})
	}

	// Background highlight 2x5 grid
	ui.Text(c, "背景颜色").FontSize(11).FontWeight(500).TextColor(pal.textMuted).Padding(6, 4, 2, 4)
	for row := 0; row < 2; row++ {
		ui.Row(c).Padding(2, 4).Gap(6).Children(func() {
			for col := 0; col < 5; col++ {
				sw := notionSwatches[row*5+col]
				bg := sw.bgColor(dark)
				fill := bg
				if sw.key == "default" {
					if dark {
						fill = ui.RGBA(255, 255, 255, 0.04)
					} else {
						fill = ui.RGB(255, 255, 255)
					}
				}
				active := colorApproxEqual(attrs.Background, bg)
				bdrW := float32(1.1)
				bdrCol := sw.bgBorder(dark)
				if active {
					bdrW = 2.0
					bdrCol = pal.textPrimary
				}
				tile := ui.Box(c).
					Width(36).Height(36).Radius(8).
					Border(bdrW, bdrCol).
					OnClick(func() {
						a.applySelectionBackground(bg, sw.key)
					})
				applyTactile(tile, fill, fill)
			}
		})
	}
}

func (a *scratchApp) renderSelBlockPicker(c *ui.Context, pal palette) {
	a.renderSelSubHeader(c, pal, "转换为")
	curLabel := a.currentBlockLabel()

	type blockChoice struct {
		badge string
		label string
		run   func()
	}
	choices := []blockChoice{
		{"T", "普通文本", func() { a.resetParagraphToBody(); a.checkDocEdited() }},
		{"H1", "一级标题", func() { a.toggleHeading(1) }},
		{"H2", "二级标题", func() { a.toggleHeading(2) }},
		{"H3", "三级标题", func() { a.toggleHeading(3) }},
		{"☑", "待办清单", func() { a.doc.ToggleList(richtext.Tasks); a.checkDocEdited() }},
		{"•", "无序列表", func() { a.doc.ToggleList(richtext.Bullets); a.checkDocEdited() }},
		{"1.", "有序列表", func() { a.doc.ToggleList(richtext.Numbers); a.checkDocEdited() }},
		{"❝", "引用块", func() { a.doc.ToggleQuote(); a.checkDocEdited() }},
		{"{}", "代码块", func() { a.doc.ToggleCodeBlock(); a.checkDocEdited() }},
	}

	for _, ch := range choices {
		item := ch
		active := item.label == curLabel
		row := ui.Row(c).
			FillWidth().
			Height(28).
			Padding(0, 8).
			Gap(8).
			Radius(6).
			AlignItems(ui.Center).
			OnClick(func() {
				item.run()
				a.selMenuView = selViewMain
				if a.win != nil {
					a.win.Invalidate()
				}
			})
		bg := ui.RGBA(0, 0, 0, 0)
		if active {
			bg = pal.pillActiveBg
		}
		applyTactile(row, bg, pal.pillHoverBg).
			Children(func() {
				ui.Text(c, item.badge).Width(20).FontSize(12).FontWeight(600).TextColor(pal.textMuted)
				ui.Text(c, item.label).FontSize(12.5).TextColor(pal.textPrimary)
				ui.Spacer(c)
				if active {
					ui.Text(c, "✓").FontSize(12).FontWeight(600).TextColor(pal.accent)
				}
			})
	}
}

func (a *scratchApp) renderSelLinkEditor(c *ui.Context, pal palette) {
	a.renderSelSubHeader(c, pal, "添加链接")
	attrs := a.selectionAttributes()

	apply := func() {
		u := normalizeLinkURL(strings.TrimSpace(a.selLinkInput))
		a.doc.SetLink(u)
		a.checkDocEdited()
		a.selMenuView = selViewMain
		if a.win != nil {
			a.win.Invalidate()
		}
	}

	ui.Row(c).
		FillWidth().
		Height(30).
		Padding(0, 8).
		Radius(7).
		Background(pal.pillActiveBg).
		Border(1, pal.outerBorder).
		AlignItems(ui.Center).
		Children(func() {
			ui.TextInputBase(c, &a.selLinkInput).
				FillWidth().
				AutoFocus().
				Placeholder("https://...").
				FontSize(12.5).
				TextColor(pal.textPrimary).
				OnSubmit(apply)
		})

	ui.Row(c).FillWidth().Gap(6).Padding(4, 0, 0, 0).Children(func() {
		if attrs.Link != "" {
			rmBtn := ui.Row(c).
				Height(26).Padding(0, 10).Radius(6).
				AlignItems(ui.Center).Justify(ui.Center).
				OnClick(func() {
					a.doc.SetLink("")
					a.checkDocEdited()
					a.selMenuView = selViewMain
					if a.win != nil {
						a.win.Invalidate()
					}
				})
			applyTactile(rmBtn, pal.pillHoverBg, pal.pillActiveBg).
				Children(func() {
					ui.Text(c, "移除").FontSize(12).TextColor(pal.textMuted)
				})
		}
		ui.Spacer(c)
		okBtn := ui.Row(c).
			Height(26).Padding(0, 12).Radius(6).
			AlignItems(ui.Center).Justify(ui.Center).
			OnClick(apply)
		applyTactile(okBtn, pal.accent, pal.accent).
			Children(func() {
				ui.Text(c, "应用").FontSize(12).FontWeight(550).TextColor(ui.RGB(255, 255, 255))
			})
	})
}
