package app

import (
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
)

type slashCommand struct {
	ID       string
	Group    string
	Badge    string
	Title    string
	Shortcut string
	Keywords string
	Run      func(a *scratchApp)
}

var allSlashCommands = []slashCommand{
	// Headings
	{
		ID:       "text",
		Group:    "标题",
		Badge:    "T",
		Title:    "正文",
		Shortcut: "⌘0",
		Keywords: "text body paragraph normal p 正文 段落 还原",
		Run: func(a *scratchApp) {
			a.resetParagraphToBody()
		},
	},
	{
		ID:       "h1",
		Group:    "标题",
		Badge:    "H1",
		Title:    "一级标题",
		Shortcut: "⌘1",
		Keywords: "h1 heading1 title 标题 一级",
		Run: func(a *scratchApp) {
			a.doc.SetHeading(1)
		},
	},
	{
		ID:       "h2",
		Group:    "标题",
		Badge:    "H2",
		Title:    "二级标题",
		Shortcut: "⌘2",
		Keywords: "h2 heading2 subtitle 标题 二级",
		Run: func(a *scratchApp) {
			a.doc.SetHeading(2)
		},
	},
	{
		ID:       "h3",
		Group:    "标题",
		Badge:    "H3",
		Title:    "三级标题",
		Shortcut: "⌘3",
		Keywords: "h3 heading3 标题 三级",
		Run: func(a *scratchApp) {
			a.doc.SetHeading(3)
		},
	},

	// Lists
	{
		ID:       "todo",
		Group:    "列表",
		Badge:    "☑",
		Title:    "待办清单",
		Shortcut: "⌘↵",
		Keywords: "todo task check checklist checkbox 待办 任务 清单",
		Run: func(a *scratchApp) {
			a.doc.ToggleList(richtext.Tasks)
		},
	},
	{
		ID:       "bullet",
		Group:    "列表",
		Badge:    "•",
		Title:    "无序列表",
		Shortcut: "-",
		Keywords: "bullet ul list 无序 列表",
		Run: func(a *scratchApp) {
			a.doc.ToggleList(richtext.Bullets)
		},
	},
	{
		ID:       "number",
		Group:    "列表",
		Badge:    "1.",
		Title:    "有序列表",
		Shortcut: "1.",
		Keywords: "number numbered ol list 有序 编号 列表",
		Run: func(a *scratchApp) {
			a.doc.ToggleList(richtext.Numbers)
		},
	},

	// Inline
	{
		ID:       "bold",
		Group:    "行内格式",
		Badge:    "B",
		Title:    "粗体",
		Shortcut: "⌘B",
		Keywords: "bold strong b 粗体 加粗",
		Run: func(a *scratchApp) {
			a.doc.ToggleBold()
		},
	},
	{
		ID:       "italic",
		Group:    "行内格式",
		Badge:    "I",
		Title:    "斜体",
		Shortcut: "⌘I",
		Keywords: "italic em i 斜体",
		Run: func(a *scratchApp) {
			a.doc.ToggleItalic()
		},
	},
	{
		ID:       "underline",
		Group:    "行内格式",
		Badge:    "U",
		Title:    "下划线",
		Shortcut: "⌘U",
		Keywords: "underline u 下划线",
		Run: func(a *scratchApp) {
			a.doc.ToggleUnderline()
		},
	},
	{
		ID:       "strike",
		Group:    "行内格式",
		Badge:    "S",
		Title:    "删除线",
		Shortcut: "~~",
		Keywords: "strike strikethrough del 删除线 划掉",
		Run: func(a *scratchApp) {
			a.doc.ToggleStrikethrough()
		},
	},
	{
		ID:       "inline-code",
		Group:    "行内格式",
		Badge:    "`",
		Title:    "行内代码",
		Shortcut: "`",
		Keywords: "inline code monospace 行内代码 代码",
		Run: func(a *scratchApp) {
			a.doc.ToggleCode()
		},
	},

	// Blocks
	{
		ID:       "quote",
		Group:    "块级元素",
		Badge:    "❝",
		Title:    "引用",
		Shortcut: ">",
		Keywords: "quote blockquote 引用",
		Run: func(a *scratchApp) {
			a.doc.ToggleQuote()
		},
	},
	{
		ID:       "code",
		Group:    "块级元素",
		Badge:    "</>",
		Title:    "代码块",
		Shortcut: "```",
		Keywords: "code codeblock pre 代码 代码块",
		Run: func(a *scratchApp) {
			a.doc.ToggleCodeBlock()
		},
	},
	{
		ID:       "divider",
		Group:    "块级元素",
		Badge:    "—",
		Title:    "分割线",
		Shortcut: "---",
		Keywords: "divider hr line separator 分割线 横线",
		Run: func(a *scratchApp) {
			a.doc.InsertText("\n---\n")
		},
	},

	// Insert
	{
		ID:       "date",
		Group:    "快捷插入",
		Badge:    "D",
		Title:    "当前日期",
		Shortcut: "YYYY-MM-DD",
		Keywords: "date today day 日期 今天",
		Run: func(a *scratchApp) {
			a.doc.InsertText(time.Now().Format("2006-01-02"))
		},
	},
	{
		ID:       "time",
		Group:    "快捷插入",
		Badge:    "T",
		Title:    "当前时间",
		Shortcut: "HH:MM",
		Keywords: "time now clock 时间 现在",
		Run: func(a *scratchApp) {
			a.doc.InsertText(time.Now().Format("15:04"))
		},
	},
	{
		ID:       "datetime",
		Group:    "快捷插入",
		Badge:    "DT",
		Title:    "日期时间",
		Shortcut: "Now",
		Keywords: "datetime timestamp now 日期时间 时间戳",
		Run: func(a *scratchApp) {
			a.doc.InsertText(time.Now().Format("2006-01-02 15:04"))
		},
	},
}

type slashMatch struct {
	Active bool
	Start  int // rune offset of '/'
	End    int // rune offset of caret
	Query  string
	Items  []slashCommand
}

func (a *scratchApp) closeSlash() {
	a.slashActive = false
	a.slashStart = 0
	a.slashIdx = 0
	a.slashScrollToSel = false
}

// detectSlash only activates when the user actively types '/' (doc.Version() advances).
// Clicking or moving the caret onto an existing '/' never opens the menu.
func (a *scratchApp) detectSlash() slashMatch {
	ver := a.doc.Version()
	typed := ver != a.slashLastDocVer
	a.slashLastDocVer = ver

	anchor, caret := a.doc.Selection()
	if anchor != caret || caret <= 0 {
		a.closeSlash()
		return slashMatch{}
	}

	txt := a.doc.Text()
	paraStart, _ := txt.ParagraphRange(caret)
	if caret <= paraStart {
		a.closeSlash()
		return slashMatch{}
	}

	// Open slash menu only when the user actively typed '/' at line start or after whitespace.
	if !a.slashActive {
		if !typed {
			return slashMatch{}
		}
		prefix := txt.Slice(paraStart, caret).String()
		runes := []rune(prefix)
		n := len(runes)
		if n == 0 || runes[n-1] != '/' {
			return slashMatch{}
		}
		if n > 1 && !unicode.IsSpace(runes[n-2]) {
			return slashMatch{}
		}
		a.slashActive = true
		a.slashStart = caret - 1
		a.slashIdx = 0
		a.slashScrollToSel = false
	}

	// Validate the active slash session stays anchored to the same '/' in the same paragraph.
	if a.slashStart < paraStart || caret <= a.slashStart {
		a.closeSlash()
		return slashMatch{}
	}
	seg := txt.Slice(a.slashStart, caret).String()
	segRunes := []rune(seg)
	if len(segRunes) == 0 || segRunes[0] != '/' {
		a.closeSlash()
		return slashMatch{}
	}
	queryRunes := segRunes[1:]
	if len(queryRunes) > 20 {
		a.closeSlash()
		return slashMatch{}
	}
	for _, r := range queryRunes {
		if unicode.IsSpace(r) {
			a.closeSlash()
			return slashMatch{}
		}
	}

	query := string(queryRunes)
	items := filterSlashCommands(query)
	if len(items) == 0 {
		return slashMatch{}
	}
	if a.slashIdx >= len(items) || a.slashIdx < 0 {
		a.slashIdx = 0
	}
	return slashMatch{
		Active: true,
		Start:  a.slashStart,
		End:    caret,
		Query:  query,
		Items:  items,
	}
}

func filterSlashCommands(query string) []slashCommand {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return allSlashCommands
	}
	var out []slashCommand
	for _, cmd := range allSlashCommands {
		hay := strings.ToLower(cmd.ID + " " + cmd.Group + " " + cmd.Title + " " + cmd.Keywords)
		if strings.Contains(hay, q) {
			out = append(out, cmd)
		}
	}
	return out
}

func (a *scratchApp) executeSlash(m slashMatch, idx int) {
	if !m.Active || idx < 0 || idx >= len(m.Items) {
		return
	}
	cmd := m.Items[idx]
	a.doc.Edit(func(e *richtext.Edit) {
		e.ReplaceString(m.Start, m.End, "", richtext.Attributes{})
		e.Select(m.Start, m.Start)
	})
	cmd.Run(a)
	a.closeSlash()
	a.slashLastDocVer = a.doc.Version()
	a.checkDocEdited()
	if a.win != nil {
		a.win.Invalidate()
	}
}

func (a *scratchApp) resetParagraphToBody() {
	_, caret := a.doc.Selection()
	txt := a.doc.Text()
	start, end := txt.ParagraphRange(caret)
	a.doc.Edit(func(e *richtext.Edit) {
		e.FormatParagraphs(start, end, func(p *richtext.ParagraphStyle) {
			p.Heading = 0
			p.List = richtext.NoList
			p.Checked = false
			p.Quote = false
			p.QuoteDepth = 0
			p.CodeBlock = false
		})
	})
}

func (a *scratchApp) renderSlashOverlay(c *ui.Context, pal palette, m slashMatch, edRect ui.Rect) {
	if !m.Active || len(m.Items) == 0 {
		return
	}
	winW, winH := c.Size()
	menuW := float32(236)
	rowH := float32(30)
	groupH := float32(22)
	gap := float32(2)

	groups := 0
	lastGroup := ""
	for _, item := range m.Items {
		if item.Group != lastGroup {
			groups++
			lastGroup = item.Group
		}
	}
	naturalH := float32(len(m.Items))*rowH + float32(groups)*groupH + float32(len(m.Items)+groups)*gap + 14
	maxCapH := float32(300)
	if naturalH > maxCapH {
		naturalH = maxCapH
	}

	// CaretRect is relative to the editor element's top-left; convert to window coordinates.
	baseX := edRect.X
	baseY := edRect.Y
	if baseY <= 0 {
		baseX = 22
		baseY = 50
	}

	caretX := baseX
	caretTop := baseY
	caretBottom := baseY + 22
	if r, ok := a.doc.CaretRect(); ok {
		caretX = baseX + r.X
		caretTop = baseY + r.Y
		caretBottom = baseY + r.Y + r.H
	}

	const margin = float32(8)
	x := caretX
	if x+menuW > winW-12 {
		x = winW - menuW - 12
	}
	if x < 12 {
		x = 12
	}

	availBelow := winH - 12 - (caretBottom + margin)
	availAbove := (caretTop - margin) - 44

	var y, menuH float32
	if availBelow >= naturalH || availBelow >= 150 || availBelow >= availAbove {
		y = caretBottom + margin
		menuH = naturalH
		if availBelow < menuH {
			menuH = availBelow
		}
		if menuH < 108 {
			menuH = 108
		}
	} else {
		menuH = naturalH
		if availAbove < menuH {
			menuH = availAbove
		}
		if menuH < 108 {
			menuH = 108
		}
		y = caretTop - margin - menuH
		if y < 44 {
			y = 44
		}
	}

	menuBg := ui.RGBA(34, 34, 38, 0.96)
	if !c.Theme().Dark {
		menuBg = ui.RGBA(255, 255, 255, 0.97)
	}

	ui.Overlay(c, func() {
		ui.Column(c).
			Absolute().
			Left(x).
			Top(y).
			Width(menuW).
			Height(menuH).
			Padding(6).
			Radius(12).
			Background(menuBg).
			Border(1, pal.outerBorder).
			Shadow(0, 10, 28, 0, ui.RGBA(0, 0, 0, 0.28)).
			Children(func() {
				ui.Scroll(c).
					Fill().
					KeepScrollbars(true).
					Children(func() {
						scrollToSel := a.slashScrollToSel
						a.slashScrollToSel = false
						ui.Column(c).
							FillWidth().
							Padding(0, 14, 0, 0).
							Gap(gap).
							Children(func() {
								curGroup := ""
								for i, item := range m.Items {
									if item.Group != curGroup {
										curGroup = item.Group
										topPad := float32(6)
										if i == 0 {
											topPad = 2
										}
										ui.Row(c).
											FillWidth().
											Padding(topPad, 8, 2, 8).
											Children(func() {
												ui.Text(c, curGroup).
													FontSize(11).
													FontWeight(600).
													TextColor(pal.textSubtle)
											})
									}

									idx := i
									cmd := item
									selected := idx == a.slashIdx
									row := ui.Row(c).
										FillWidth().
										Height(rowH).
										Padding(0, 8).
										Gap(8).
										Radius(6).
										Cursor(ui.CursorPointer).
										AlignItems(ui.Center).
										OnClick(func() {
											a.executeSlash(m, idx)
										})
									if selected {
										row = row.Background(pal.pillActiveBg)
										if scrollToSel {
											row = row.ScrollIntoView()
										}
									} else if row.Hovered() {
										row = row.Background(pal.pillHoverBg)
									}
									row.Children(func() {
										badge := ui.Row(c).
											Width(22).
											Height(20).
											Radius(5).
											AlignItems(ui.Center).
											Justify(ui.Center).
											Background(pal.pillHoverBg)
										if selected {
											badge = badge.Background(pal.accentBg)
										}
										badge.Children(func() {
											bt := ui.Text(c, cmd.Badge).FontSize(11).FontWeight(600)
											if selected {
												bt.TextColor(pal.accent)
											} else {
												bt.TextColor(pal.textMuted)
											}
										})

										ui.Text(c, cmd.Title).
											FontSize(12.5).
											TextColor(pal.textPrimary)

										ui.Spacer(c)

										if cmd.Shortcut != "" {
											sc := cmd.Shortcut
											if strings.HasPrefix(sc, "⌘") {
												sc = modShortcut(strings.TrimPrefix(sc, "⌘"))
											}
											ui.Text(c, sc).
												FontSize(10.5).
												TextColor(pal.textSubtle)
										}
									})
								}
							})
					})
			})
	})
}
