package store

import (
	"sort"
	"strings"
	"time"
)

// Tag is one label a node carries. Automatic tags come from the file itself
// (kind, format, creation and modification dates); the rest are the user's.
type Tag struct {
	Label string
	Auto  bool
}

// kindLabel names a node kind in Chinese, the way the tags read.
func kindLabel(n *Node) string {
	switch n.Kind {
	case KindFolder:
		return "目录"
	case KindLink:
		return "链接"
	case KindDoc:
		return "文档"
	default:
		return "笔记"
	}
}

// formatLabel names a document's format from its extension.
func formatLabel(ext string) string {
	switch strings.ToLower(ext) {
	case "doc", "docx", "rtf":
		return "Word"
	case "xls", "xlsx", "csv":
		return "Excel"
	case "ppt", "pptx":
		return "PPT"
	case "pdf":
		return "PDF"
	case "png", "jpg", "jpeg", "gif", "webp", "bmp", "svg":
		return "图片"
	case "txt", "md", "markdown":
		return "文本"
	}
	return ""
}

// TagsOf returns the automatic tags of a node followed by the user's tags.
func (w *Workspace) TagsOf(rel string) []Tag {
	n := w.Find(rel)
	if n == nil {
		return nil
	}
	// the first tag is always the type, with the format for documents
	kind := kindLabel(n)
	if n.Kind == KindDoc {
		// the payload's extension, not the .doc descriptor's
		if f := formatLabel(n.DocKind); f != "" {
			kind = "文档 · " + f
		}
	}
	out := []Tag{{Label: kind, Auto: true}}
	created, updated := w.nodeTimes(rel)
	if !created.IsZero() {
		out = append(out, Tag{Label: "创建 " + created.Format("2006-01-02 15:04:05"), Auto: true})
	}
	if !updated.IsZero() {
		out = append(out, Tag{Label: "更新 " + updated.Format("2006-01-02 15:04:05"), Auto: true})
	}
	for _, t := range w.Meta.Tags[rel] {
		out = append(out, Tag{Label: t})
	}
	return out
}

// UserTags returns the tags the user typed for a node.
func (w *Workspace) UserTags(rel string) []string { return w.Meta.Tags[rel] }

// SetTags replaces the user tags of a node. The input may separate tags with
// commas, Chinese commas, semicolons or spaces.
func (w *Workspace) SetTags(rel, input string) error {
	if w.Meta.Tags == nil {
		w.Meta.Tags = map[string][]string{}
	}
	tags := splitTags(input)
	if len(tags) == 0 {
		delete(w.Meta.Tags, rel)
	} else {
		w.Meta.Tags[rel] = tags
	}
	return w.saveMeta()
}

func splitTags(input string) []string {
	fields := strings.FieldsFunc(input, func(r rune) bool {
		switch r {
		case ',', '，', ';', '；', '、', ' ', '\t', '\n', '#':
			return true
		}
		return false
	})
	seen := map[string]bool{}
	var out []string
	for _, f := range fields {
		t := strings.TrimSpace(f)
		if t == "" || seen[strings.ToLower(t)] {
			continue
		}
		seen[strings.ToLower(t)] = true
		if len([]rune(t)) > 24 {
			t = string([]rune(t)[:24])
		}
		out = append(out, t)
	}
	return out
}

// AllUserTags lists every user tag in the workspace with its node count.
func (w *Workspace) AllUserTags() map[string]int {
	out := map[string]int{}
	for _, tags := range w.Meta.Tags {
		for _, t := range tags {
			out[t]++
		}
	}
	return out
}

// SortedUserTags returns the user tags sorted for display.
func (w *Workspace) SortedUserTags() []string {
	counts := w.AllUserTags()
	out := make([]string, 0, len(counts))
	for t := range counts {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

// nodeTimes reports the creation and modification times of a node's file.
func (w *Workspace) nodeTimes(rel string) (created, updated time.Time) {
	st, err := osStat(w.abs(rel))
	if err != nil {
		return time.Time{}, time.Time{}
	}
	return creationTime(st), st.ModTime()
}

// normalizeTag lets a filter match a tag regardless of case and spacing.
func normalizeTag(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// HasTag reports whether a node carries the given tag (user or automatic).
func (w *Workspace) HasTag(rel, tag string) bool {
	want := normalizeTag(tag)
	if want == "" {
		return true
	}
	for _, t := range w.TagsOf(rel) {
		if normalizeTag(t.Label) == want {
			return true
		}
	}
	return false
}
