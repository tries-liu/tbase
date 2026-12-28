package vapp

import (
	"strings"

	"github.com/vivaui/viva/ui"

	"tbase/internal/store"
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
// wikiChoice is one picker row: a note or a folder a [[link]] can point at.
type wikiChoice struct {
	Label  string
	Insert string // path written inside [[...]]
	Rel    string
	Folder bool
	Create bool // "new note with this title"
	Path   string
}

// buildWikiChoices lists notes and folders matching the typed fragment. Names
// that repeat elsewhere are offered with their path, which is how links to a
// same-named note in another folder stay unambiguous.
func (a *App) buildWikiChoices(query, currentTitle string) []wikiChoice {
	base := strings.ToLower(strings.TrimSpace(query))
	counts := map[string]int{}
	var all []*store.Node
	var walk func(n *store.Node)
	walk = func(n *store.Node) {
		for _, c := range n.Children {
			if c.Kind == store.KindNote || c.Kind == store.KindFolder {
				all = append(all, c)
				if c.Kind == store.KindNote {
					counts[strings.ToLower(c.Name)]++
				}
			}
			walk(c)
		}
	}
	if a.ws.Tree != nil {
		walk(a.ws.Tree)
	}

	var out []wikiChoice
	if q := strings.TrimSpace(query); q != "" {
		out = append(out, wikiChoice{Label: q, Insert: q, Create: true})
	}
	for _, n := range all {
		if n.Kind == store.KindNote && strings.EqualFold(n.Name, currentTitle) {
			continue
		}
		if base != "" &&
			!strings.Contains(strings.ToLower(n.Name), base) &&
			!strings.Contains(strings.ToLower(n.Rel), base) {
			continue
		}
		insert := strings.TrimSuffix(n.Rel, ".md")
		label := n.Name
		if n.Kind == store.KindNote && counts[strings.ToLower(n.Name)] > 1 {
			insert = strings.TrimSuffix(n.Rel, ".md")
			label = n.Name
		} else {
			insert = n.Name
		}
		// folders are addressed by path when nested; a bare folder name is
		// ambiguous, so keep the path for them
		if n.Kind == store.KindFolder && strings.Contains(n.Rel, "/") {
			insert = n.Rel
		}
		path := n.Rel
		if n.Kind == store.KindNote {
			path = strings.TrimSuffix(path, ".md")
		}
		out = append(out, wikiChoice{Label: label, Insert: insert, Rel: n.Rel,
			Folder: n.Kind == store.KindFolder, Path: path})
		if len(out) >= 10 {
			break
		}
	}
	return out
}

// linkPicker draws the suggestions for the block being edited and keeps them
// for the Enter / Tab / arrow keys the editor handles.
func (a *App) linkPicker(currentTitle string) {
	start, query, ok := pendingWikiQuery(a.editBuf)
	if !ok {
		a.wikiChoices = nil
		return
	}
	a.wikiQueryStart = start
	a.wikiChoices = a.buildWikiChoices(query, currentTitle)
	if query != a.wikiQuery {
		a.wikiQuery = query
		a.wikiIdx = 0
	}
	if a.wikiIdx >= len(a.wikiChoices) {
		a.wikiIdx = 0
	}

	panel := ui.Column().FillWidth().Gap(2).Pad(6).Radius(8).Border(1, colLine).Background(colBar)
	panel.Children(func() {
		if len(a.wikiChoices) == 0 {
			ui.Text("没有匹配的笔记或目录").FontSize(11).Color(colMuted).Pad(4)
			return
		}
		ui.Text("插入链接到（↑↓ 选择，Tab 补全）").FontSize(10).Color(colMuted).PadLeft(4)
		for i, ch := range a.wikiChoices {
			idx := i
			choice := ch
			row := ui.Row().FillWidth().Gap(8).Pad(5).Radius(5).Items(ui.Center).Hit(ui.ID(), choice.Rel)
			if a.wikiIdx == idx {
				row = row.Background(colSelect)
			}
			row.Children(func() {
				switch {
				case choice.Create:
					ui.Icon(icoPlus).Width(13).Height(13).Color(colMuted)
				case choice.Folder:
					ui.Icon(icoFolder).Width(13).Height(13).Color(colDocFolder)
				default:
					ui.Icon(icoNote).Width(13).Height(13).Color(colDocNote)
				}
				ui.Column().FillWidth().Gap(1).Children(func() {
					if choice.Create {
						ui.Text("新建笔记「" + choice.Label + "」").FontSize(12).Color(colText)
						ui.Text("回车或 Tab 创建，并插入链接").FontSize(10).Color(colMuted)
						return
					}
					highlightText(choice.Label, query, 12)
					if choice.Path != "" && choice.Path != choice.Label {
						ui.Text(choice.Path).FontSize(10).Color(colMuted)
					}
				})
			})
			if row.Clicked() {
				a.wikiIdx = idx
				a.applyWikiChoice()
			}
		}
	})
}

// applyWikiChoice completes the open "[[" with the highlighted suggestion.
func (a *App) applyWikiChoice() bool {
	if a.wikiIdx < 0 || a.wikiIdx >= len(a.wikiChoices) {
		return false
	}
	ch := a.wikiChoices[a.wikiIdx]
	if ch.Create {
		if a.noteRel == "" {
			return false
		}
		rel, err := a.ws.CreateNote(store.ParentRel(a.noteRel), ch.Label)
		if err != nil {
			a.status = err.Error()
			return false
		}
		_ = a.ws.Reload()
		base := rel
		if i := strings.LastIndex(base, "/"); i >= 0 {
			base = base[i+1:]
		}
		ch.Insert = strings.TrimSuffix(base, ".md")
		ch.Label = ch.Insert
	}
	text := "[[" + ch.Insert + "]]"
	if ch.Insert != ch.Label && !ch.Folder && strings.Contains(ch.Insert, "/") {
		text = "[[" + ch.Insert + "|" + ch.Label + "]]"
	}
	if a.wikiQueryStart < 0 || a.wikiQueryStart > len(a.editBuf) {
		return false
	}
	a.editBuf = a.editBuf[:a.wikiQueryStart] + text
	a.seenBuf = a.editBuf
	a.wikiChoices = nil
	return true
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

// highlightText draws label with the part matching query picked out.
func highlightText(label, query string, size float32) {
	q := strings.ToLower(strings.TrimSpace(query))
	i := -1
	if q != "" {
		i = strings.Index(strings.ToLower(label), q)
	}
	if i < 0 {
		ui.Text(label).FontSize(size).Color(colText)
		return
	}
	runes := []rune(label)
	rs := []rune(q)
	start := len([]rune(label[:i]))
	end := start + len(rs)
	if end > len(runes) {
		end = len(runes)
	}
	ui.Row().Items(ui.Center).Children(func() {
		if start > 0 {
			ui.Text(string(runes[:start])).FontSize(size).Color(colText)
		}
		ui.Text(string(runes[start:end])).FontSize(size).Bold().Color(colAccent)
		if end < len(runes) {
			ui.Text(string(runes[end:])).FontSize(size).Color(colText)
		}
	})
}
