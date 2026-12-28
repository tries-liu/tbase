package vapp

import (
	"strings"
)

// wikiToMarkdown renders [[note]] as a Markdown link so the preview shows a
// proper link instead of raw brackets. The stored text keeps the wiki form.
func wikiToMarkdown(src string) string {
	src = strings.ReplaceAll(src, "【【", "[[")
	src = strings.ReplaceAll(src, "】】", "]]")
	var out strings.Builder
	inFence := false
	for _, line := range strings.Split(src, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			out.WriteString(line)
			out.WriteString("\n")
			continue
		}
		if inFence {
			out.WriteString(line)
			out.WriteString("\n")
			continue
		}
		out.WriteString(convertWikiLine(taskToGlyph(line)))
		out.WriteString("\n")
	}
	res := out.String()
	if strings.HasSuffix(src, "\n") {
		return res
	}
	return strings.TrimSuffix(res, "\n")
}

// taskToGlyph turns "- [ ] x" and "- [x] x" into "- ☐ x" and "- ☑ x". The
// renderer has no task-list support and would otherwise print the brackets.
func taskToGlyph(line string) string {
	t := strings.TrimLeft(line, " ")
	indent := line[:len(line)-len(t)]
	pairs := []struct{ from, to string }{
		{"- [ ] ", "- ☐ "}, {"* [ ] ", "* ☐ "},
		{"- [x] ", "- ☑ "}, {"- [X] ", "- ☑ "},
		{"* [x] ", "* ☑ "}, {"* [X] ", "* ☑ "},
	}
	for _, p := range pairs {
		if strings.HasPrefix(t, p.from) {
			return indent + p.to + t[len(p.from):]
		}
	}
	return line
}

func convertWikiLine(line string) string {
	if !strings.Contains(line, "[[") {
		return line
	}
	var out strings.Builder
	rest := line
	for {
		a := strings.Index(rest, "[[")
		if a < 0 {
			out.WriteString(rest)
			return out.String()
		}
		out.WriteString(rest[:a])
		after := rest[a+2:]
		b := strings.Index(after, "]]")
		if b < 0 {
			out.WriteString(rest[a:])
			return out.String()
		}
		inner := strings.TrimSpace(after[:b])
		rest = after[b+2:]
		label, target := inner, inner
		if p := strings.LastIndex(inner, "|"); p > 0 {
			target = strings.TrimSpace(inner[:p])
			label = strings.TrimSpace(inner[p+1:])
		}
		if target == "" {
			out.WriteString("[[" + inner + "]]")
			continue
		}
		// Viva 0.7.1 exits the process when a link inside a rendered block is
		// clicked, so wiki links are drawn as the link's text only; navigation
		// stays on the 链接到 chips and the backlink rows below the note.
		out.WriteString(label)
	}
}

// wikiToChips renders [[links]] as inline code chips, so they read like the
// 链接到 pills under the note. resolve returns the target's path, or "" when
// nothing matches: a missing target gets a red ✗ in the chip.
func (a *App) wikiToChips(src string) string {
	resolve := func(title string) string { return a.ws.ResolveLink(a.noteRel, title) }
	var out strings.Builder
	inFence := false
	for _, line := range strings.Split(src, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			out.WriteString(line)
			out.WriteString("\n")
			continue
		}
		if inFence {
			out.WriteString(line)
			out.WriteString("\n")
			continue
		}
		out.WriteString(chipLine(taskToGlyph(line), resolve))
		out.WriteString("\n")
	}
	res := out.String()
	if strings.HasSuffix(src, "\n") {
		return res
	}
	return strings.TrimSuffix(res, "\n")
}

// chipLine rewrites the wiki links of one line into `code` spans.
func chipLine(line string, resolve func(string) string) string {
	if !strings.Contains(line, "[[") {
		return line
	}
	var out strings.Builder
	rest := line
	for {
		i := strings.Index(rest, "[[")
		if i < 0 {
			out.WriteString(rest)
			return out.String()
		}
		out.WriteString(rest[:i])
		after := rest[i+2:]
		j := strings.Index(after, "]]")
		if j < 0 {
			out.WriteString(rest[i:])
			return out.String()
		}
		inner := strings.TrimSpace(after[:j])
		rest = after[j+2:]
		label, target := inner, inner
		if p := strings.LastIndex(inner, "|"); p > 0 {
			target = strings.TrimSpace(inner[:p])
			label = strings.TrimSpace(inner[p+1:])
		}
		if target == "" {
			out.WriteString("[[" + inner + "]]")
			continue
		}
		rel := resolve(target)
		mark := ""
		if rel == "" {
			mark = "✗ "
		}
		out.WriteString("`" + mark + label + "`")
	}
}

// wikiSeg is one run of a block: plain text, or a [[link]] turned into a pill.
type wikiSeg struct {
	Text  string
	Link  bool
	Label string
	Rel   string
}

// splitWikiSegments breaks a block into text runs and link pills, so a note
// with links keeps the same pills the 链接到 row uses.
func splitWikiSegments(src string) []wikiSeg {
	src = strings.ReplaceAll(src, "【【", "[[")
	src = strings.ReplaceAll(src, "】】", "]]")
	var out []wikiSeg
	for {
		i := strings.Index(src, "[[")
		if i < 0 {
			out = append(out, wikiSeg{Text: src})
			return out
		}
		j := strings.Index(src[i:], "]]")
		if j < 0 {
			out = append(out, wikiSeg{Text: src})
			return out
		}
		j += i
		if i > 0 {
			out = append(out, wikiSeg{Text: src[:i]})
		}
		inner := strings.TrimSpace(src[i+2 : j])
		label, target := inner, inner
		if p := strings.LastIndex(inner, "|"); p > 0 {
			target = strings.TrimSpace(inner[:p])
			label = strings.TrimSpace(inner[p+1:])
		}
		out = append(out, wikiSeg{Link: true, Label: label, Text: target})
		src = src[j+2:]
	}
}

// hasWikiLink reports whether a block carries at least one [[link]].
func hasWikiLink(src string) bool {
	return strings.Contains(strings.ReplaceAll(src, "【【", "[["), "[[")
}
