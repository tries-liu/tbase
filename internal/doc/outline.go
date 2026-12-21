package doc

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Entry is one line of a document's table of contents: a heading of a Word
// file, a slide of a deck, or a sheet of a workbook.
type Entry struct {
	Level int    // 1 for top-level headings, deeper for subsections
	Text  string // heading text, slide title, or sheet name
	Note  string // optional right-hand hint ("第 3 页", "第 2 张表")
}

// Outline reads just the structure of a document. Full text is left to the
// system viewer; this is what the preview panel lists.
func Outline(path string) ([]Entry, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".docx":
		return docxOutline(path)
	case ".pptx":
		return pptxOutline(path)
	case ".xlsx":
		return xlsxOutline(path)
	}
	return nil, errors.New("这种格式没有内置目录")
}

// docxOutline collects paragraphs whose style or outline level says heading.
func docxOutline(path string) ([]Entry, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return nil, errors.New("无法打开 Word 文档")
	}
	defer z.Close()
	f, err := z.Open("word/document.xml")
	if err != nil {
		return nil, errors.New("不是有效的 .docx 文件")
	}
	defer f.Close()

	type style struct {
		Val string `xml:"val,attr"`
	}
	type para struct {
		Style      style `xml:"pPr>pStyle"`
		OutlineLvl *struct {
			Val string `xml:"val,attr"`
		} `xml:"pPr>outlineLvl"`
		Texts []string `xml:"r>t"`
	}
	var body struct {
		Paras []para `xml:"body>p"`
	}
	if err := xml.NewDecoder(f).Decode(&body); err != nil {
		return nil, fmt.Errorf("解析 Word 文档失败: %w", err)
	}

	var out []Entry
	var loose []Entry // numbered lines, used when the file styles nothing
	for _, p := range body.Paras {
		text := strings.TrimSpace(strings.Join(p.Texts, ""))
		if text == "" {
			continue
		}
		level := headingLevel(p.Style.Val)
		if level == 0 && p.OutlineLvl != nil {
			if n, err := strconv.Atoi(p.OutlineLvl.Val); err == nil && n >= 0 && n < 9 {
				level = n + 1
			}
		}
		if level > 0 {
			out = append(out, Entry{Level: level, Text: text})
			continue
		}
		if lv := numberedLevel(text); lv > 0 {
			loose = append(loose, Entry{Level: lv, Text: text})
		}
	}
	if len(out) == 0 {
		out = loose
	}
	if len(out) > 200 {
		out = out[:200]
	}
	return out, nil
}

// headingLevel maps a Word paragraph style name to a heading depth, or 0.
func headingLevel(style string) int {
	s := strings.ToLower(strings.ReplaceAll(style, " ", ""))
	if strings.HasPrefix(s, "heading") {
		if n, err := strconv.Atoi(strings.TrimPrefix(s, "heading")); err == nil {
			return clampLevel(n)
		}
	}
	if strings.HasPrefix(style, "标题") {
		if n, err := strconv.Atoi(strings.TrimPrefix(style, "标题")); err == nil {
			return clampLevel(n)
		}
	}
	return 0
}

func clampLevel(n int) int {
	if n < 1 {
		return 1
	}
	if n > 9 {
		return 9
	}
	return n
}

var numberedRe = regexp.MustCompile(`^(\d+(?:\.\d+)*)(?:\s|、|\.|[^\x00-\x7f])`)

// numberedLevel guesses a heading from "1.2 标题" or "4.1通信协议" lines, for
// Word files that only look like headings because of their numbering. Chinese
// documents glue the number to the text, and their table of contents glues the
// page number after it, so the dot count is the level signal.
func numberedLevel(text string) int {
	runes := []rune(text)
	if len(runes) > 40 || strings.ContainsAny(text, "。；;") {
		return 0
	}
	m := numberedRe.FindStringSubmatch(text)
	if m == nil || len(m[1]) > 12 {
		return 0
	}
	return clampLevel(strings.Count(m[1], ".") + 1)
}

// pptxOutline lists slides by their title: the first text of each slide.
func pptxOutline(path string) ([]Entry, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return nil, errors.New("无法打开 PowerPoint 文件")
	}
	defer z.Close()

	names := slideNames(z)
	if len(names) == 0 {
		return nil, errors.New("幻灯片文件是空的")
	}
	var out []Entry
	for i, name := range names {
		f, err := z.Open(name)
		if err != nil {
			continue
		}
		type span struct {
			Text []string `xml:"t"`
		}
		type para struct {
			Spans []span `xml:"r"`
		}
		var slide struct {
			Paras []para `xml:"cSld>spTree>sp>txBody>p"`
		}
		err = xml.NewDecoder(f).Decode(&slide)
		f.Close()
		if err != nil {
			continue
		}
		title := ""
		for _, p := range slide.Paras {
			var sb strings.Builder
			for _, sp := range p.Spans {
				sb.WriteString(strings.Join(sp.Text, ""))
			}
			if t := strings.TrimSpace(sb.String()); t != "" && hasWord(t) {
				title = t
				break
			}
		}
		if title == "" {
			title = "（无标题）"
		}
		out = append(out, Entry{Level: 1, Text: title, Note: fmt.Sprintf("第 %d 页", i+1)})
	}
	return out, nil
}

// slideNames returns slide part names in numeric order (slide2 before slide10).
func slideNames(z *zip.ReadCloser) []string {
	var names []string
	for _, f := range z.File {
		if strings.HasPrefix(f.Name, "ppt/slides/slide") && strings.HasSuffix(f.Name, ".xml") {
			names = append(names, f.Name)
		}
	}
	sort.Slice(names, func(i, j int) bool { return slideNum(names[i]) < slideNum(names[j]) })
	return names
}

func slideNum(name string) int {
	base := strings.TrimSuffix(filepath.Base(name), ".xml")
	n, _ := strconv.Atoi(strings.TrimPrefix(base, "slide"))
	return n
}

// xlsxOutline lists the workbook's sheets in their declared order.
func xlsxOutline(path string) ([]Entry, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return nil, errors.New("无法打开 Excel 文件")
	}
	defer z.Close()

	var out []Entry
	if f, err := z.Open("xl/workbook.xml"); err == nil {
		type sheet struct {
			Name string `xml:"name,attr"`
		}
		var wb struct {
			Sheets []sheet `xml:"sheets>sheet"`
		}
		err := xml.NewDecoder(f).Decode(&wb)
		f.Close()
		if err == nil {
			for i, s := range wb.Sheets {
				name := strings.TrimSpace(s.Name)
				if name == "" {
					name = fmt.Sprintf("第 %d 张表", i+1)
				}
				out = append(out, Entry{Level: 1, Text: name, Note: fmt.Sprintf("第 %d 张表", i+1)})
			}
		}
	}
	if len(out) > 0 {
		return out, nil
	}
	// No workbook part: fall back to the worksheet files themselves.
	for i, name := range sheetParts(z) {
		out = append(out, Entry{Level: 1, Text: strings.TrimSuffix(filepath.Base(name), ".xml"),
			Note: fmt.Sprintf("第 %d 张表", i+1)})
	}
	if len(out) == 0 {
		return nil, errors.New("Excel 文件里没有工作表")
	}
	return out, nil
}

func sheetParts(z *zip.ReadCloser) []string {
	var names []string
	for _, f := range z.File {
		if strings.HasPrefix(f.Name, "xl/worksheets/sheet") && strings.HasSuffix(f.Name, ".xml") {
			names = append(names, f.Name)
		}
	}
	sort.Strings(names)
	return names
}
