package vapp

import (
	"strings"

	"github.com/vivaui/viva/ui"
)

// pendingWikiQuery reports the text after the last unclosed "[[" of a block.
// It is the fragment the user is still typing, so the link picker can offer
// the notes that match it.
func pendingWikiQuery(src string) (start int, query string, ok bool) {
	src = strings.ReplaceAll(src, "【【", "[[")
	if i := strings.LastIndex(src, "[["); i >= 0 {
		if strings.Contains(src[i+2:], "]]") {
			return 0, "", false
		}
		q := src[i+2:]
		if strings.ContainsRune(q, '\n') || len([]rune(q)) > 24 {
			return 0, "", false
		}
		return i, q, true
	}
	return 0, "", false
}

// linkPicker draws the note suggestions for the block being edited. Picking one
// completes the "[[" fragment into a full [[note]] link.
func (a *App) linkPicker(currentTitle string) {
	start, query, ok := pendingWikiQuery(a.editBuf)
	if !ok {
		return
	}
	names := a.ws.NoteNames()
	var matches []string
	q := strings.ToLower(strings.TrimSpace(query))
	for _, n := range names {
		if strings.EqualFold(n, currentTitle) {
			continue
		}
		if q == "" || strings.Contains(strings.ToLower(n), q) {
			matches = append(matches, n)
			if len(matches) >= 8 {
				break
			}
		}
	}

	panel := ui.Column().FillWidth().Gap(2).Pad(6).Radius(8).Border(1, colLine).Background(colBar)
	panel.Children(func() {
		if len(matches) == 0 {
			ui.Text("没有匹配的笔记").FontSize(11).Color(colMuted).Pad(4)
			return
		}
		ui.Text("插入链接到").FontSize(10).Color(colMuted).PadLeft(4)
		for _, name := range matches {
			title := name
			row := ui.Row().FillWidth().Gap(6).Pad(5).Radius(5).Hit(ui.ID(), title)
			row.Children(func() {
				ui.Icon(icoNote).Width(13).Height(13).Color(colDocNote)
				ui.Text(title).FontSize(12).Color(colText)
			})
			if row.Clicked() {
				a.editBuf = a.editBuf[:start] + "[[" + title + "]]"
				a.seenBuf = a.editBuf
			}
		}
	})
}

// insertLinkPicker appends "[[" at the end of the block being edited, so the
// picker shows up without typing the brackets by hand.
func (a *App) insertLinkBrackets() {
	if a.editIdx < 0 {
		return
	}
	if _, _, ok := pendingWikiQuery(a.editBuf); ok {
		return
	}
	if a.editBuf != "" && !strings.HasSuffix(a.editBuf, " ") && !strings.HasSuffix(a.editBuf, "\n") {
		a.editBuf += " "
	}
	a.editBuf += "[["
	a.seenBuf = a.editBuf
}
