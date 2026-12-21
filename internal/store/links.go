package store

import (
	"strings"
	"unicode/utf8"
)

// LinkTarget is one [[wiki link]] found in a note.
type LinkTarget struct {
	Raw   string // the text between [[ and ]]
	Title string // Raw without an alias
	Alias string // the part after |, if any
	Rel   string // resolved note path, empty when nothing matches
}

// linkRef is a backlink edge: the note that wrote the link and the line it sits
// on.
type linkRef struct {
	Source string
	Line   int
	Text   string
}

// linksReady makes sure the link index matches the notes on disk.
func (w *Workspace) linksReady() {
	if !w.linkDirty && w.fwd != nil {
		return
	}
	w.rebuildLinks()
}

func (w *Workspace) markLinksDirty() { w.linkDirty = true }

// rebuildLinks scans every note once, resolving [[links]] by note title.
func (w *Workspace) rebuildLinks() {
	fwd := map[string][]LinkTarget{}
	back := map[string][]linkRef{}
	if w.Tree != nil {
		titles := w.noteTitles()
		var walk func(n *Node)
		walk = func(n *Node) {
			for _, c := range n.Children {
				if c.Kind == KindNote {
					body, err := w.ReadNote(c.Rel)
					if err == nil {
						for line, targets := range scanLinks(body) {
							for _, t := range targets {
								t.Rel = resolveTitle(titles, t.Title)
								fwd[c.Rel] = append(fwd[c.Rel], t)
								if t.Rel != "" && t.Rel != c.Rel {
									back[t.Rel] = append(back[t.Rel], linkRef{
										Source: c.Rel,
										Line:   line,
										Text:   linkLine(body, line),
									})
								}
							}
						}
					}
				}
				walk(c)
			}
		}
		walk(w.Tree)
	}
	w.fwd, w.back, w.linkDirty = fwd, back, false
}

// noteTitles maps a lowercased title and path to a note's relative path.
func (w *Workspace) noteTitles() map[string]string {
	out := map[string]string{}
	var walk func(n *Node)
	walk = func(n *Node) {
		for _, c := range n.Children {
			if c.Kind == KindNote {
				out[strings.ToLower(c.Name)] = c.Rel
				out[strings.ToLower(c.Rel)] = c.Rel
				out[strings.ToLower(trimExt(baseName(c.Rel)))] = c.Rel
			}
			walk(c)
		}
	}
	if w.Tree != nil {
		walk(w.Tree)
	}
	return out
}

func resolveTitle(titles map[string]string, title string) string {
	t := strings.ToLower(strings.TrimSpace(title))
	if t == "" {
		return ""
	}
	if rel, ok := titles[t]; ok {
		return rel
	}
	// a bare name may also match a note anywhere in the tree
	for k, rel := range titles {
		if strings.HasSuffix(k, "/"+t) {
			return rel
		}
	}
	return ""
}

// normalizeWikiBrackets makes a full-width bracket pair, which a Chinese input
// method produces for "[[", read as a wiki link.
func normalizeWikiBrackets(s string) string {
	s = strings.ReplaceAll(s, "【【", "[[")
	s = strings.ReplaceAll(s, "】】", "]]")
	return s
}

// scanLinks returns, per 1-based line, the links on that line.
func scanLinks(body string) map[int][]LinkTarget {
	out := map[int][]LinkTarget{}
	body = normalizeWikiBrackets(body)
	for i, line := range strings.Split(body, "\n") {
		rest := line
		for {
			a := strings.Index(rest, "[[")
			if a < 0 {
				break
			}
			after := rest[a+2:]
			b := strings.Index(after, "]]")
			if b < 0 {
				break
			}
			inner := strings.TrimSpace(after[:b])
			rest = after[b+2:]
			if inner == "" || strings.ContainsAny(inner, "\n[]") {
				continue
			}
			t := LinkTarget{Raw: inner, Title: inner}
			if p := strings.LastIndex(inner, "|"); p > 0 {
				t.Title = strings.TrimSpace(inner[:p])
				t.Alias = strings.TrimSpace(inner[p+1:])
			}
			out[i+1] = append(out[i+1], t)
		}
	}
	return out
}

func linkLine(body string, line int) string {
	lines := strings.Split(body, "\n")
	if line < 1 || line > len(lines) {
		return ""
	}
	s := strings.TrimSpace(lines[line-1])
	if utf8.RuneCountInString(s) > 80 {
		s = string([]rune(s)[:80]) + "…"
	}
	return s
}

// Outgoing returns the links a note writes.
func (w *Workspace) Outgoing(rel string) []LinkTarget {
	w.linksReady()
	return w.fwd[rel]
}

// Backlinks returns the notes that link to rel, with the line they wrote.
func (w *Workspace) Backlinks(rel string) []linkRef {
	w.linksReady()
	return w.back[rel]
}

// BacklinkHit is a Backlinks entry prepared for the interface.
type BacklinkHit struct {
	Rel   string
	Title string
	Line  int
	Text  string
}

// BacklinkHits lists the notes referring to rel.
func (w *Workspace) BacklinkHits(rel string) []BacklinkHit {
	var out []BacklinkHit
	for _, r := range w.Backlinks(rel) {
		title := trimExt(baseName(r.Source))
		if n := w.Find(r.Source); n != nil {
			title = n.Name
		}
		out = append(out, BacklinkHit{Rel: r.Source, Title: title, Line: r.Line, Text: r.Text})
	}
	return out
}

// FindByTitle resolves a note by its display name or by its path.
func (w *Workspace) FindByTitle(title string) *Node {
	t := strings.TrimSpace(title)
	if t == "" {
		return nil
	}
	rel := resolveTitle(w.noteTitles(), t)
	if rel == "" {
		return nil
	}
	return w.Find(rel)
}

// NoteNames lists every note title, for the link picker.
func (w *Workspace) NoteNames() []string {
	var out []string
	var walk func(n *Node)
	walk = func(n *Node) {
		for _, c := range n.Children {
			if c.Kind == KindNote {
				out = append(out, c.Name)
			}
			walk(c)
		}
	}
	if w.Tree != nil {
		walk(w.Tree)
	}
	return out
}
