package store

import (
	"strings"
	"sync"
	"time"

	"tbase/internal/doc"
)

// docCache keeps the extracted text of Office files so repeated searches do
// not unzip the same document again.
type docCacheEntry struct {
	mod  time.Time
	text string
	ok   bool
}

var (
	docCacheMu sync.Mutex
	docCache   = map[string]docCacheEntry{}
)

// DocText returns the searchable text of a document node, extracting Office
// contents on first use. An unsupported format yields an empty string.
func (w *Workspace) DocText(rel string) string {
	n := w.Find(rel)
	if n == nil || n.Kind != KindDoc {
		return ""
	}
	d, err := w.ReadDoc(rel)
	if err != nil {
		return ""
	}
	path := w.DocPath(d)

	var mod time.Time
	if st, err := osStat(path); err == nil {
		mod = st.ModTime()
	}

	docCacheMu.Lock()
	entry, hit := docCache[path]
	docCacheMu.Unlock()
	if hit && entry.mod.Equal(mod) {
		return entry.text
	}

	text, err := doc.Convert(path)
	if err != nil {
		text = ""
	}
	docCacheMu.Lock()
	docCache[path] = docCacheEntry{mod: mod, text: text, ok: err == nil}
	docCacheMu.Unlock()
	return text
}

// matchDoc scans an extracted document for the query and returns the matching
// lines with their numbers.
func (w *Workspace) matchDoc(hit Hit, rel, q string, limit int, dst []Hit) []Hit {
	text := w.DocText(rel)
	if text == "" {
		return dst
	}
	if q == "" {
		return append(dst, hit)
	}
	for i, line := range strings.Split(text, "\n") {
		if len(dst) >= limit {
			return dst
		}
		if strings.Contains(strings.ToLower(line), q) {
			h := hit
			h.Line = i + 1
			h.Text = strings.TrimSpace(line)
			dst = append(dst, h)
			if len(dst) >= limit {
				return dst
			}
		}
	}
	return dst
}
