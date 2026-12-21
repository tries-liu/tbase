package vapp

import (
	"fmt"

	"github.com/vivaui/viva/ui"

	"tbase/internal/store"
)

// linkSection renders the note's outgoing [[wiki links]] and its backlinks.
func (a *App) linkSection(node *store.Node) {
	out := a.ws.Outgoing(node.Rel)
	back := a.ws.BacklinkHits(node.Rel)
	if len(out) == 0 && len(back) == 0 {
		return
	}

	ui.Column().FillWidth().Gap(6).MarginTop(24).Children(func() {
		ui.Column().FillWidth().Height(1).Background(colLine)

		if len(out) > 0 {
			ui.Text("链接到").FontSize(11).Color(colMuted).MarginTop(10)
			ui.Flow().FillWidth().Gap(6).Children(func() {
				for _, t := range out {
					target := t
					label := target.Title
					if target.Alias != "" {
						label = target.Alias
					}
					if target.Rel == "" {
						orphan := ui.Row().Items(ui.Center).Height(24).PadSides(3, 10, 3, 10).
							Radius(12).Border(1, colLine).Hit(ui.ID(), label)
						orphan.Children(func() {
							ui.Text("未找到 · " + label).FontSize(11).Color(colMuted)
						})
						continue
					}
					chip := ui.Row().Items(ui.Center).Height(24).PadSides(3, 10, 3, 10).
						Radius(12).Background(colSelect).Hit(ui.ID(), label)
					chip.Children(func() {
						ui.Text(label).FontSize(11).Color(colAccent)
					})
					if chip.Clicked() {
						a.sel = target.Rel
						a.selectNode(target.Rel)
					}
				}
			})
		}

		if len(back) > 0 {
			ui.Text(fmt.Sprintf("反向链接 · %d", len(back))).FontSize(11).Color(colMuted).MarginTop(12)
			for _, h := range back {
				hit := h
				row := ui.Row().FillWidth().Gap(8).Pad(8).Radius(6).Hit(ui.ID(), hit.Rel)
				row.Children(func() {
					ui.Icon(icoNote).Width(14).Height(14)
					ui.Column().FillWidth().Gap(2).Children(func() {
						ui.Text(hit.Title).FontSize(12).Bold().Color(colText)
						ui.Text(fmt.Sprintf("第 %d 行 · %s", hit.Line, hit.Text)).FontSize(11).Color(colMuted)
					})
				})
				if row.Clicked() {
					a.sel = hit.Rel
					a.selectNode(hit.Rel)
				}
			}
		}
	})
}
