package vapp

import (
	"fmt"
	"strings"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"tbase/internal/store"
)

// linkSection renders the note's outgoing [[wiki links]] and its backlinks.
func (a *App) linkSection(node *store.Node) {
	out := a.ws.Outgoing(node.Rel)
	back := a.ws.BacklinkHits(node.Rel)
	counts := a.ws.TitleCounts()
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
					// same-named notes would look identical: name the folder
					if target.Rel != "" {
						base := strings.TrimSuffix(relBaseName(target.Rel), ".md")
						if counts[strings.ToLower(base)] > 1 {
							if dir := store.ParentRel(target.Rel); dir != "" {
								label += " · " + dir
							}
						}
					}
					if target.Rel == "" {
						orphan := ui.Row().Items(ui.Center).Height(24).PadSides(3, 10, 3, 10).
							Radius(12).Border(1, colDanger).
							HitWith(ui.ID(), "缺失 "+label, gfx.HitOptions{Cursor: gfx.PointerCursorHand}).
							Tooltip("目标不存在，点一下可以照常搜索")
						orphan.Children(func() {
							ui.Text("✗ " + label).FontSize(11).Color(colDanger)
						})
						if orphan.Clicked() {
							a.openSearchTag(label)
						}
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
						title := hit.Title
						if dir := store.ParentRel(hit.Rel); dir != "" {
							title += " · " + dir
						}
						ui.Text(title).FontSize(12).Bold().Color(colText)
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
