package vapp

import (
	"strings"

	"github.com/vivaui/viva/ui"
)

// outlineItem is one heading of the open note.
type outlineItem struct {
	level  int
	text   string
	block  int // index in a.blocks
	offset float32
}

// outlineOf lists the headings of the blocks, with the scroll offset each one
// sits at (the same heights blockView reserves).
func (a *App) outlineOf() []outlineItem {
	var out []outlineItem
	y := float32(24) // the column's top padding
	for i, b := range a.blocks {
		trimmed := strings.TrimSpace(b.text)
		if lvl, text, ok := headingOf(trimmed); ok {
			out = append(out, outlineItem{level: lvl, text: text, block: i, offset: y})
		}
		y += previewHeight(b.text) + 4
	}
	return out
}

// headingOf reads an ATX heading line.
func headingOf(line string) (level int, text string, ok bool) {
	n := 0
	for n < len(line) && line[n] == '#' && n < 6 {
		n++
	}
	if n == 0 {
		return 0, "", false
	}
	if n < len(line) && line[n] != ' ' {
		return 0, "", false
	}
	text = strings.TrimSpace(line[n:])
	if text == "" {
		return 0, "", false
	}
	return n, text, true
}

// outlinePanel draws the note's headings on the right; a click scrolls the
// document to that heading.
func (a *App) outlinePanel() {
	isNote := a.selIsNote()
	items := a.outlineOf()
	ui.Column().Width(212).FillHeight().Background(colSidebar).Children(func() {
		ui.Row().FillWidth().Height(38).PadX(12).Items(ui.Center).Children(func() {
			ui.Text("大纲").FontSize(12).Bold().Color(colMuted)
			ui.Spacer().FillWidth()
			if ui.Button("×").Clicked() {
				a.outlineOpen = false
			}
		})
		ui.Scroll().Fill().Children(func() {
			ui.Column().FillWidth().Pad(6).Gap(1).Children(func() {
				if !isNote {
					ui.Text("选择一个笔记查看大纲").FontSize(11).Color(colMuted).Pad(8)
					return
				}
				if len(items) == 0 {
					ui.Text("这篇笔记还没有标题").FontSize(11).Color(colMuted).Pad(8)
					return
				}
				for _, it := range items {
					item := it
					row := ui.Row().FillWidth().Height(26).Radius(6).PadSides(2, 6, 2, float32(6+(item.level-1)*12)).
						Items(ui.Center).Hit(ui.ID(), item.text)
					row.Children(func() {
						if item.level == 1 {
							ui.Text(item.text).FontSize(12).Bold().Color(colText)
							return
						}
						ui.Text(item.text).FontSize(12).Color(colText)
					})
					if row.Clicked() {
						a.jumpTo(item.offset)
					}
				}
			})
		})
	})
}

// jumpTo scrolls the note to a heading.
func (a *App) jumpTo(offset float32) {
	if a.scroll != nil {
		a.scroll.ScrollTo(offset)
	}
}
