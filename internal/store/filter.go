package store

import (
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// NodesOnDay lists every node whose creation or modification falls on day.
func (w *Workspace) NodesOnDay(day time.Time) []Hit {
	year, month, d := day.Date()
	var hits []Hit
	var walk func(n *Node)
	walk = func(n *Node) {
		for _, c := range n.Children {
			created, updated := w.nodeTimes(c.Rel)
			if sameDay(created, year, month, d) || sameDay(updated, year, month, d) {
				hits = append(hits, Hit{Rel: c.Rel, Title: c.Name, Target: kindLabel(c)})
			}
			walk(c)
		}
	}
	if w.Tree != nil {
		walk(w.Tree)
	}
	sort.SliceStable(hits, func(i, j int) bool { return strings.ToLower(hits[i].Title) < strings.ToLower(hits[j].Title) })
	return hits
}

func sameDay(t time.Time, year int, month time.Month, day int) bool {
	if t.IsZero() {
		return false
	}
	y, m, d := t.Date()
	return y == year && m == month && d == day
}

// DayCounts reports how many nodes fall on each day of the given month, keyed
// by day of month.
func (w *Workspace) DayCounts(year int, month time.Month) map[int]int {
	out := map[int]int{}
	var walk func(n *Node)
	walk = func(n *Node) {
		for _, c := range n.Children {
			created, updated := w.nodeTimes(c.Rel)
			for _, t := range []time.Time{created, updated} {
				if t.IsZero() {
					continue
				}
				if y, m, d := t.Date(); y == year && m == month {
					out[d]++
				}
			}
			walk(c)
		}
	}
	if w.Tree != nil {
		walk(w.Tree)
	}
	return out
}

// TagIndex counts every tag in the workspace: the automatic kind tags first,
// then the user's tags.
func (w *Workspace) TagIndex() map[string]int {
	out := map[string]int{}
	var walk func(n *Node)
	walk = func(n *Node) {
		for _, c := range n.Children {
			out[kindLabel(c)]++
			if c.Kind == KindDoc {
				if f := formatLabel(filepath.Ext(c.Rel)); f != "" {
					out[f]++
				}
			}
			for _, t := range w.Meta.Tags[c.Rel] {
				out[t]++
			}
			walk(c)
		}
	}
	if w.Tree != nil {
		walk(w.Tree)
	}
	return out
}

// TagNames lists the tag index keys, automatic ones first and the rest sorted.
func (w *Workspace) TagNames() []string {
	index := w.TagIndex()
	auto := []string{}
	user := []string{}
	for name := range index {
		switch name {
		case "目录", "笔记", "链接", "文档", "Word", "Excel", "PPT", "PDF", "图片", "文本":
			auto = append(auto, name)
		default:
			user = append(user, name)
		}
	}
	order := []string{"目录", "笔记", "链接", "文档", "Word", "Excel", "PPT", "PDF", "图片", "文本"}
	out := make([]string, 0, len(index))
	for _, name := range order {
		for _, a := range auto {
			if a == name {
				out = append(out, name)
			}
		}
	}
	sort.Strings(user)
	return append(out, user...)
}
