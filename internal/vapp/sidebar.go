package vapp

import (
	"fmt"
	"strings"
	"time"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"tbase/internal/store"
)

// leftRail is the narrow strip of view switches: catalog, calendar, tags.
// A click picks a view; a click on the empty space beneath hides the panel.
func (a *App) leftRail() {
	ui.Column().Width(40).FillHeight().Background(colBar).Children(func() {
		entries := []struct {
			mode int
			icon gfx.Icon
			name string
		}{
			{0, icoFolder, "目录"},
			{2, icoCalendar, "日历"},
			{1, icoTag, "标签"},
		}
		for _, e := range entries {
			entry := e
			a.railButton(entry.icon, entry.name, a.navOpen && a.sideMode == entry.mode, func() {
				a.sideMode = entry.mode
				a.navOpen = true
			})
		}
		blank := ui.Column().FillWidth().FillHeight().Hit(ui.ID(), "收起导航")
		if blank.Clicked() {
			a.renamingRel = ""
			a.navOpen = !a.navOpen
		}
	})
}

// rightRail is the outline switch on the right edge.
func (a *App) rightRail() {
	ui.Column().Width(40).FillHeight().Background(colBar).Children(func() {
		a.railButton(icoOutline, "大纲", a.outlineOpen, func() {
			a.outlineOpen = !a.outlineOpen
		})
		blank := ui.Column().FillWidth().FillHeight().Hit(ui.ID(), "收起大纲")
		if blank.Clicked() {
			a.renamingRel = ""
			a.outlineOpen = !a.outlineOpen
		}
	})
}

// railButton is one icon-only switch of a rail.
func (a *App) railButton(icon gfx.Icon, name string, active bool, onClick func()) {
	btn := ui.Column().Width(40).Height(40).Items(ui.Center).Justify(ui.Center).
		HitWith(ui.ID(), name, gfx.HitOptions{Cursor: gfx.PointerCursorHand, Hint: name}).Tooltip(name)
	if active {
		btn = btn.Background(colSelect)
	}
	btn.Children(func() {
		ui.Icon(icon).Width(18).Height(18).Color(railInk(active))
	})
	if btn.Clicked() {
		onClick()
	}
}

func railInk(active bool) ui.Color {
	if active {
		return colAccent
	}
	return colMuted
}

// navPanel is the column the left rail switches between.
func (a *App) navPanel() {
	panel := ui.Column().Width(a.navSplit.Pos).FillHeight().Background(colSidebar).
		Hit(ui.ID(), "导航区")
	if panel.Clicked() {
		// a click on the panel's empty space leaves rename mode
		a.renamingRel = ""
	}
	panel.Children(func() {
		ui.Row().FillWidth().Height(38).PadX(12).Items(ui.Center).Children(func() {
			ui.Text(navTitle(a.sideMode)).FontSize(12).Bold().Color(colMuted)
		})
		switch a.sideMode {
		case 1:
			a.tagPanel()
		case 2:
			a.calendarPanel()
		default:
			a.catalogPanel()
		}
	})
}

func navTitle(mode int) string {
	switch mode {
	case 1:
		return "标签"
	case 2:
		return "日历"
	}
	return "目录"
}

func (a *App) selIsNote() bool {
	n := a.ws.Find(a.sel)
	return n != nil && n.Kind == store.KindNote
}

func (a *App) catalogPanel() {
	if a.dragIDs == nil {
		// Row identities are stable across paints, so the map only grows.
		a.dragIDs = map[gfx.Name]string{}
	}
	ui.Scroll().Fill().Children(func() {
		ui.Column().FillWidth().Pad(6).Gap(1).Children(func() {
			if a.ws.Tree == nil || len(a.ws.Tree.Children) == 0 {
				// an empty knowledge base still needs a first step
				ui.Text("这里还没有内容").FontSize(12).Color(colMuted).Pad(8)
				if ui.Button("＋ 新建笔记或目录").Clicked() {
					a.sel = ""
					a.openNew(0)
				}
				return
			}
			a.treeRows(a.ws.Tree, 0)
		})
	})
}

// tagPanel lists every tag with its count; a click filters the document list.
func (a *App) tagPanel() {
	index := a.ws.TagIndex()
	names := a.ws.TagNames()
	ui.Scroll().Fill().Children(func() {
		ui.Column().FillWidth().Pad(6).Gap(1).Children(func() {
			if len(names) == 0 {
				ui.Text("还没有标签").FontSize(12).Color(colMuted).Pad(8)
			}
			autoSeen := false
			for _, name := range names {
				tag := name
				count := index[tag]
				isAuto := isAutoTag(tag)
				if !isAuto && !autoSeen {
					autoSeen = true
					ui.Column().FillWidth().Height(1).Background(colLine).MarginY(6)
					ui.Text("我的标签").FontSize(11).Color(colMuted).PadLeft(8).PadBottom(2)
				}
				row := ui.Row().FillWidth().Height(26).PadX(8).Gap(6).Items(ui.Center).Radius(6).
					Hit(ui.ID(), tag)
				if a.hasFilterTag(tag) {
					row = row.Background(colSelect)
				}
				row.Children(func() {
					ui.Icon(icoTag).Width(13).Height(13).Color(iconTagColor(isAuto))
					ui.Text(tag).FontSize(12).Color(colText)
					ui.Spacer().FillWidth()
					ui.Text(fmt.Sprintf("%d", count)).FontSize(11).Color(colMuted)
				})
				if row.Clicked() {
					a.toggleFilterTag(tag)
				}
			}
		})
	})
}

func isAutoTag(tag string) bool {
	switch tag {
	case "目录", "笔记", "链接", "文档", "Word", "Excel", "PPT", "PDF", "图片", "文本":
		return true
	}
	return false
}

func iconTagColor(auto bool) ui.Color {
	if auto {
		return colMuted
	}
	return colAccent
}

// calendarPanel shows one month; a day with content is clickable.
func (a *App) calendarPanel() {
	if a.calYear == 0 {
		now := time.Now()
		a.calYear, a.calMonth = now.Year(), now.Month()
	}
	counts := a.ws.DayCounts(a.calYear, a.calMonth)

	ui.Column().FillWidth().Pad(10).Gap(6).Children(func() {
		ui.Row().FillWidth().Items(ui.Center).Gap(4).Children(func() {
			if ui.Button("‹").Clicked() {
				a.shiftMonth(-1)
			}
			ui.Text(fmt.Sprintf("%d 年 %d 月", a.calYear, int(a.calMonth))).FontSize(13).Bold()
			if ui.Button("›").Clicked() {
				a.shiftMonth(1)
			}
			ui.Spacer().FillWidth()
			if ui.Button("今天").Clicked() {
				now := time.Now()
				a.calYear, a.calMonth = now.Year(), now.Month()
			}
		})
		ui.Row().FillWidth().Children(func() {
			for _, w := range []string{"一", "二", "三", "四", "五", "六", "日"} {
				ui.Column().Grow(1).Items(ui.Center).Children(func() {
					ui.Text(w).FontSize(10).Color(colMuted)
				})
			}
		})
		a.calendarGrid(counts)
		if !a.filterDay.IsZero() {
			ui.Text("已筛选：" + a.filterDay.Format("2006-01-02")).FontSize(11).Color(colAccent).PadTop(4)
			if ui.Button("清除日期筛选").Clicked() {
				a.clearFilter()
			}
		}
	})
}

func (a *App) calendarGrid(counts map[int]int) {
	first := time.Date(a.calYear, a.calMonth, 1, 0, 0, 0, 0, time.Local)
	offset := (int(first.Weekday()) + 6) % 7 // Monday first
	daysInMonth := time.Date(a.calYear, a.calMonth+1, 0, 0, 0, 0, 0, time.Local).Day()
	today := time.Now()

	day := 1
	for week := 0; week < 6 && day <= daysInMonth; week++ {
		ui.Row().FillWidth().Children(func() {
			for slot := 0; slot < 7; slot++ {
				if week == 0 && slot < offset {
					ui.Column().Grow(1).Height(30)
					continue
				}
				if day > daysInMonth {
					ui.Column().Grow(1).Height(30)
					continue
				}
				d := day
				day++
				count := counts[d]
				cell := ui.Column().Grow(1).Height(30).Radius(6).Items(ui.Center).Justify(ui.Center).
					Hit(ui.ID(), fmt.Sprintf("%d日", d))
				if count > 0 {
					cell = cell.Background(colDayMark)
				}
				if today.Year() == a.calYear && today.Month() == a.calMonth && today.Day() == d {
					cell = cell.Border(1, colAccent)
				}
				if !a.filterDay.IsZero() && a.filterDay.Year() == a.calYear &&
					a.filterDay.Month() == a.calMonth && a.filterDay.Day() == d {
					cell = cell.Background(colSelect).Border(1, colAccent)
				}
				cell.Children(func() {
					ui.Text(fmt.Sprintf("%d", d)).FontSize(10).Color(colText)
					if count > 0 {
						ui.Text(fmt.Sprintf("%d", count)).FontSize(8).Color(colMuted)
					}
				})
				if cell.Clicked() && count > 0 {
					a.setFilterDay(time.Date(a.calYear, a.calMonth, d, 0, 0, 0, 0, time.Local))
				}
			}
		})
	}
}

func (a *App) shiftMonth(delta int) {
	t := time.Date(a.calYear, a.calMonth, 1, 0, 0, 0, 0, time.Local).AddDate(0, delta, 0)
	a.calYear, a.calMonth = t.Year(), t.Month()
}

// ---------- filtering ----------

// hasFilterTag reports whether a tag takes part in the current filter.
func (a *App) hasFilterTag(tag string) bool {
	for _, t := range a.filterTags {
		if t == tag {
			return true
		}
	}
	return false
}

// toggleFilterTag adds or removes one tag; the filter keeps nodes that carry
// every selected tag.
func (a *App) toggleFilterTag(tag string) {
	if a.hasFilterTag(tag) {
		out := a.filterTags[:0]
		for _, t := range a.filterTags {
			if t != tag {
				out = append(out, t)
			}
		}
		a.filterTags = out
	} else {
		a.filterTags = append(append([]string{}, a.filterTags...), tag)
	}
	a.filterDay = time.Time{}
	a.runTagFilter()
}

func (a *App) runTagFilter() {
	if len(a.filterTags) == 0 {
		a.filterHits = nil
		return
	}
	a.filterHits = a.ws.SearchTags("", a.filterTags, 500)
}

func (a *App) setFilterDay(day time.Time) {
	a.filterDay = day
	a.filterTags = nil
	a.filterHits = a.ws.NodesOnDay(day)
}

func (a *App) clearFilter() {
	a.filterTags = nil
	a.filterDay = time.Time{}
	a.filterHits = nil
}

func (a *App) filterActive() bool {
	return len(a.filterTags) > 0 || !a.filterDay.IsZero()
}

// filterView lists the nodes the active tag or date filter selects.
func (a *App) filterView() {
	title := "标签：" + strings.Join(a.filterTags, " + ")
	if !a.filterDay.IsZero() {
		title = "日期：" + a.filterDay.Format("2006-01-02")
	}
	ui.Column().Fill().Children(func() {
		ui.Row().FillWidth().PadSides(24, 20, 10, 24).Items(ui.Center).Gap(10).Children(func() {
			ui.Text(title).FontSize(20).Bold().Color(colText)
			ui.Text(fmt.Sprintf("%d 项", len(a.filterHits))).FontSize(12).Color(colMuted)
			ui.Spacer().FillWidth()
			if ui.Button("清除筛选").Clicked() {
				a.clearFilter()
			}
		})
		a.tagChipsRow()
		ui.Scroll().Fill().Children(func() {
			ui.Column().FillWidth().PadSides(20, 20, 20, 20).Gap(2).Children(func() {
				if len(a.filterHits) == 0 {
					ui.Text("这个条件下没有内容").FontSize(13).Color(colMuted).Pad(12)
				}
				for _, h := range a.filterHits {
					hit := h
					node := a.ws.Find(hit.Rel)
					if node == nil {
						continue
					}
					row := ui.Row().FillWidth().Height(46).PadX(10).Gap(10).Items(ui.Center).Radius(8).
						Hit(ui.ID(), hit.Rel)
					row.Children(func() {
						ui.Icon(iconFor(node)).Width(16).Height(16).Color(iconColor(node))
						ui.Column().Gap(1).Children(func() {
							ui.Text(node.Name).FontSize(13).Color(colText)
							ui.Text(hit.Rel).FontSize(10).Color(colMuted)
						})
					})
					if row.Clicked() {
						a.clearFilter()
						a.sel = hit.Rel
						a.selectNode(hit.Rel)
					}
				}
			})
		})
	})
}

// tagChipsRow shows the tags taking part in the filter; clicking one drops it.
func (a *App) tagChipsRow() {
	if len(a.filterTags) == 0 {
		return
	}
	ui.Row().Gap(6).PadLeft(24).Children(func() {
		for _, name := range a.filterTags {
			tag := name
			chip := ui.Row().Items(ui.Center).Height(22).PadSides(3, 9, 3, 9).Radius(11).
				Background(colSelect).Hit(ui.ID(), tag)
			chip.Children(func() { ui.Text(tag + " ×").FontSize(11).Color(colMuted) })
			if chip.Clicked() {
				a.toggleFilterTag(tag)
			}
		}
	})
}

func (a *App) filterSummary() string {
	if !a.filterDay.IsZero() {
		return "日期筛选 " + a.filterDay.Format("01-02")
	}
	if len(a.filterTags) > 0 {
		return "标签 " + strings.Join(a.filterTags, " + ")
	}
	return ""
}

// ensure the store types stay referenced from this file's helpers.
var _ = store.KindNote
var _ = strings.TrimSpace
