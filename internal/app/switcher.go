package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/wangshi/scratchpad/internal/store"
)

var (
	iconNotes = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><rect x="4.5" y="2.5" width="9" height="9" rx="2"/><path d="M11.5 11.5v1a1.5 1.5 0 0 1-1.5 1.5H4A1.5 1.5 0 0 1 2.5 12.5V6.5A1.5 1.5 0 0 1 4 5h.5"/></svg>`))
	iconTrash = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M2.5 4.2h11M6 4.2V2.8a.8.8 0 0 1 .8-.8h2.4a.8.8 0 0 1 .8.8v1.4M4 4.2l.7 9a1.2 1.2 0 0 0 1.2 1.1h4.2a1.2 1.2 0 0 0 1.2-1.1l.7-9"/></svg>`))
)

func (a *scratchApp) openSwitcher() {
	if err := a.flushNow("autosave"); err != nil {
		return
	}
	a.refreshMetas()
	a.mu.Lock()
	a.switcherOpen = true
	a.switcherQuery = ""
	a.switcherIdx = 0
	a.confirmDelete = ""
	a.toolbarPop = popupNone
	a.mu.Unlock()
	if a.win != nil {
		a.win.Invalidate()
	}
}

func (a *scratchApp) closeSwitcher() {
	a.mu.Lock()
	a.switcherOpen = false
	a.switcherQuery = ""
	a.switcherIdx = 0
	a.confirmDelete = ""
	a.mu.Unlock()
	if a.win != nil {
		a.win.Invalidate()
	}
}

func (a *scratchApp) toggleSwitcher() {
	a.mu.Lock()
	open := a.switcherOpen
	a.mu.Unlock()
	if open {
		a.closeSwitcher()
	} else {
		a.openSwitcher()
	}
}

func (a *scratchApp) refreshMetas() {
	metas, err := a.store.ListNoteMetas()
	if err != nil {
		return
	}
	a.mu.Lock()
	a.metas = metas
	a.mu.Unlock()
}

func (a *scratchApp) filteredMetas(query string) []store.NoteMeta {
	a.mu.Lock()
	metas := append([]store.NoteMeta(nil), a.metas...)
	a.mu.Unlock()

	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return metas
	}
	var out []store.NoteMeta
	for _, m := range metas {
		if strings.Contains(strings.ToLower(m.Name), q) {
			out = append(out, m)
		}
	}
	return out
}

func formatRelativeTime(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "Just now"
	case d < time.Hour:
		return fmt.Sprintf("Edited %dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("Edited %dh ago", int(d.Hours()))
	case d < 48*time.Hour:
		return "Yesterday"
	case d < 30*24*time.Hour:
		return fmt.Sprintf("Edited %dd ago", int(d.Hours()/24))
	default:
		return t.Format("2006-01-02")
	}
}

func (a *scratchApp) renderSwitcherOverlay(c *ui.Context, pal palette) {
	a.mu.Lock()
	open := a.switcherOpen
	active := a.activeNote
	a.mu.Unlock()
	if !open {
		return
	}

	items := a.filteredMetas(a.switcherQuery)
	qTrim := strings.TrimSpace(a.switcherQuery)
	exactMatch := false
	for _, m := range items {
		if strings.EqualFold(m.Name, qTrim) {
			exactMatch = true
			break
		}
	}
	showCreate := qTrim != "" && !exactMatch
	totalRows := len(items)
	if showCreate {
		totalRows++
	}
	if a.switcherIdx >= totalRows {
		a.switcherIdx = 0
	}
	if a.switcherIdx < 0 {
		a.switcherIdx = 0
	}

	submitSwitcher := func() {
		if a.switcherIdx < len(items) {
			a.switchNote(items[a.switcherIdx].Name)
			a.closeSwitcher()
		} else if showCreate {
			created, err := a.store.CreateNote(qTrim)
			if err == nil {
				a.refreshMetas()
				a.switchNote(created)
			}
			a.closeSwitcher()
		}
	}

	c.OnWindowShortcut(0, ui.KeyEscape, func() {
		a.closeSwitcher()
	})
	c.OnWindowShortcut(0, ui.KeyDown, func() {
		if totalRows > 0 {
			a.switcherIdx = (a.switcherIdx + 1) % totalRows
			if a.win != nil {
				a.win.Invalidate()
			}
		}
	})
	c.OnWindowShortcut(0, ui.KeyUp, func() {
		if totalRows > 0 {
			a.switcherIdx = (a.switcherIdx - 1 + totalRows) % totalRows
			if a.win != nil {
				a.win.Invalidate()
			}
		}
	})
	c.OnWindowShortcut(0, ui.KeyEnter, submitSwitcher)

	winW, winH := c.Size()
	modalW := winW - 48
	if modalW > 380 {
		modalW = 380
	}
	if modalW < 260 {
		modalW = 260
	}
	modalMaxH := winH - 120
	if modalMaxH > 360 {
		modalMaxH = 360
	}
	if modalMaxH < 180 {
		modalMaxH = 180
	}
	left := (winW - modalW) / 2
	top := float32(72)

	cardBg := ui.RGBA(36, 36, 40, 0.96)
	backdrop := ui.RGBA(0, 0, 0, 0.22)
	selectedBg := ui.RGBA(255, 255, 255, 0.09)
	blueDot := ui.Hex("#3B82F6")
	if !c.Theme().Dark {
		cardBg = ui.RGBA(246, 247, 248, 0.96)
		backdrop = ui.RGBA(0, 0, 0, 0.10)
		selectedBg = ui.RGBA(0, 0, 0, 0.065)
	}

	ui.Overlay(c, func() {
		// Full-window backdrop: click outside modal to dismiss
		ui.Box(c).
			Absolute().
			Left(0).
			Top(0).
			Width(winW).
			Height(winH).
			Background(backdrop).
			OnClick(func() {
				a.closeSwitcher()
			})

		// Centered Raycast Notes "Search for notes..." modal
		ui.Column(c).
			Absolute().
			Left(left).
			Top(top).
			Width(modalW).
			MaxHeight(modalMaxH).
			Radius(16).
			Background(cardBg).
			Border(1, pal.outerBorder).
			Shadow(0, 14, 36, 0, ui.RGBA(0, 0, 0, 0.26)).
			Children(func() {
				// Search input bar
				ui.Row(c).
					FillWidth().
					Height(46).
					Padding(0, 16).
					AlignItems(ui.Center).
					BorderWidth(0, 0, 1, 0).
					BorderColor(pal.hairline).
					Children(func() {
						ui.TextInputBase(c, &a.switcherQuery).
							FillWidth().
							AutoFocus().
							FontSize(14).
							TextColor(pal.textPrimary).
							PlaceholderColor(pal.textSubtle).
							Placeholder("Search for notes...").
							OnSubmit(submitSwitcher)
					})

				// Section label
				ui.Row(c).
					FillWidth().
					Padding(10, 16, 4, 16).
					Children(func() {
						ui.Text(c, "Notes").
							FontSize(11.5).
							FontWeight(550).
							TextColor(pal.textMuted)
					})

				// Scrollable notes list
				ui.Scroll(c).
					FillWidth().
					Grow(1).
					Padding(4, 8, 8, 8).
					Children(func() {
						ui.Column(c).
							FillWidth().
							Gap(2).
							Children(func() {
								canDelete := len(a.metas) > 1
								for i, meta := range items {
									idx := i
									m := meta
									isCurrent := m.Name == active
									isSelected := idx == a.switcherIdx

									row := ui.Row(c).
										FillWidth().
										Padding(9, 12).
										Gap(8).
										Radius(10).
										AlignItems(ui.Center)
									if isSelected {
										row = row.Background(selectedBg)
									}
									row.Children(func() {
										// Left: clickable title + subtitle (sibling to action buttons so no click bubbling)
										ui.Column(c).
											Grow(1).
											Gap(3).
											OnClick(func() {
												a.switchNote(m.Name)
												a.closeSwitcher()
											}).
											Children(func() {
												ui.Text(c, m.Name).
													FontSize(13.5).
													FontWeight(600).
													TextColor(pal.textPrimary)

												ui.Row(c).
													Gap(5).
													AlignItems(ui.Center).
													Children(func() {
														if isCurrent {
															ui.Box(c).
																Width(6).
																Height(6).
																Radius(3).
																Background(blueDot)
															ui.Textf(c, "Current  •  %d characters", m.Chars).
																FontSize(11.5).
																TextColor(pal.textMuted)
														} else {
															ui.Textf(c, "%s  •  %d characters", formatRelativeTime(m.ModTime), m.Chars).
																FontSize(11.5).
																TextColor(pal.textMuted)
														}
													})
											})

										// Right: Pin note icon
										pinBtn := ui.Row(c).
											Width(26).
											Height(26).
											Radius(6).
											AlignItems(ui.Center).
											Justify(ui.Center).
											OnClick(func() {
												_, _ = a.store.TogglePinNote(m.Name)
												a.refreshMetas()
												if a.win != nil {
													a.win.Invalidate()
												}
											})
										if m.Pinned {
											pinBtn = pinBtn.Background(pal.accentBg)
										}
										pinBtn.Children(func() {
											if m.Pinned {
												ui.Icon(c, iconPinFilled).FontSize(12).TextColor(pal.accent)
											} else {
												ui.Icon(c, iconPinOff).FontSize(12).TextColor(pal.textMuted)
											}
										})

										// Right: Delete note with inline two-step confirmation
										if canDelete {
											a.mu.Lock()
											confirming := a.confirmDelete == m.Name
											a.mu.Unlock()
											if confirming {
												ui.Row(c).
													Padding(4, 8).
													Radius(6).
													Background(pal.accent).
													AlignItems(ui.Center).
													OnClick(func() {
														a.mu.Lock()
														a.confirmDelete = ""
														a.mu.Unlock()
														a.deleteNote(m.Name)
														a.refreshMetas()
														if a.win != nil {
															a.win.Invalidate()
														}
													}).
													Children(func() {
														ui.Text(c, "确认删除").FontSize(11).FontWeight(600).TextColor(ui.RGB(255, 255, 255))
													})
												ui.Row(c).
													Padding(4, 6).
													Radius(6).
													Background(pal.pillHoverBg).
													AlignItems(ui.Center).
													OnClick(func() {
														a.mu.Lock()
														a.confirmDelete = ""
														a.mu.Unlock()
														if a.win != nil {
															a.win.Invalidate()
														}
													}).
													Children(func() {
														ui.Text(c, "取消").FontSize(11).TextColor(pal.textMuted)
													})
											} else {
												ui.Row(c).
													Width(26).
													Height(26).
													Radius(6).
													AlignItems(ui.Center).
													Justify(ui.Center).
													OnClick(func() {
														a.mu.Lock()
														a.confirmDelete = m.Name
														a.mu.Unlock()
														if a.win != nil {
															a.win.Invalidate()
														}
													}).
													Children(func() {
														ui.Icon(c, iconTrash).FontSize(12).TextColor(pal.textMuted)
													})
											}
										}
									})
								}

								if showCreate {
									isSelected := a.switcherIdx == len(items)
									createRow := ui.Row(c).
										FillWidth().
										Padding(9, 12).
										Gap(8).
										Radius(10).
										AlignItems(ui.Center).
										OnClick(func() {
											created, err := a.store.CreateNote(qTrim)
											if err == nil {
												a.refreshMetas()
												a.switchNote(created)
											}
											a.closeSwitcher()
										})
									if isSelected {
										createRow = createRow.Background(selectedBg)
									}
									createRow.Children(func() {
										ui.Icon(c, iconPlus).FontSize(12).TextColor(pal.accent)
										ui.Textf(c, "Create \"%s\"", qTrim).
											FontSize(13).
											FontWeight(550).
											TextColor(pal.textPrimary)
									})
								}
							})
					})
			})
	})
}
