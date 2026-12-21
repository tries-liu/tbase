// Package doc extracts readable text from Office files (OOXML) so tbase can
// preview and search them without shipping a native converter.
package doc

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"tbase/internal/pdfx"
)

// Convert turns a document into Markdown for preview and full-text search.
func Convert(path string) (string, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".docx":
		return docx(path)
	case ".xlsx":
		return xlsx(path)
	case ".pptx":
		return pptx(path)
	case ".pdf":
		return pdfText(path)
	case ".txt", ".md", ".markdown", ".csv", ".json", ".log":
		f, err := zipOpen(path)
		_ = f
		_ = err
		return plain(path)
	}
	return "", errors.New("这种格式暂不支持内置预览，请用系统程序打开")
}

// pdfText renders the text of every page as Markdown, which is what preview
// and full-text search read.
func pdfText(path string) (string, error) {
	nl := string(rune(10))
	d, err := pdfx.Open(path)
	if err != nil {
		return "", err
	}
	var out []string
	pages := d.PageCount()
	if pages > 80 {
		pages = 80
	}
	for i := 1; i <= pages; i++ {
		text, err := d.PageText(i)
		if err != nil || strings.TrimSpace(text) == "" {
			continue
		}
		out = append(out, fmt.Sprintf("## 第 %d 页", i)+nl+nl+text)
	}
	if len(out) == 0 {
		return "", errors.New("这个 PDF 没有可提取的文字（可能是扫描件）")
	}
	full := strings.Join(out, nl+nl)
	if len(full) > 200000 {
		full = full[:200000]
	}
	return full, nil
}

// oneLine folds a cell's line breaks and tabs so a table row stays one row.
func oneLine(s string) string {
	s = strings.NewReplacer(string(rune(13))+string(rune(10)), " ", string(rune(10)), " ", string(rune(13)), " ", string(rune(9)), " ").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

func plain(path string) (string, error) {
	data, err := readFile(path)
	if err != nil {
		return "", err
	}
	s := string(data)
	if len(s) > 200000 {
		s = s[:200000] + "\n\n…（内容过长，已截断）"
	}
	return s, nil
}

func docx(path string) (string, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return "", errors.New("无法打开 Word 文档")
	}
	defer z.Close()
	f, err := z.Open("word/document.xml")
	if err != nil {
		return "", errors.New("不是有效的 .docx 文件")
	}
	defer f.Close()

	type run struct {
		Text string `xml:"t"`
	}
	type para struct {
		Style struct {
			Val string `xml:"val,attr"`
		} `xml:"pPr>pStyle"`
		Runs []run `xml:"r"`
	}
	type cell struct {
		Paras []para `xml:"p"`
	}
	type row struct {
		Cells []cell `xml:"tc"`
	}
	type table struct {
		Rows []row `xml:"tr"`
	}
	type body struct {
		Paras  []para  `xml:"p"`
		Tables []table `xml:"tbl"`
	}
	var document struct {
		Body body `xml:"body"`
	}
	if err := xml.NewDecoder(f).Decode(&document); err != nil {
		return "", fmt.Errorf("解析 Word 文档失败: %w", err)
	}
	b := document.Body

	var out []string
	emit := func(p para) {
		var sb strings.Builder
		for _, r := range p.Runs {
			sb.WriteString(r.Text)
		}
		text := strings.TrimSpace(sb.String())
		if text == "" {
			return
		}
		if style := strings.ToLower(p.Style.Val); strings.HasPrefix(style, "heading") {
			lvl := 2
			if n, err := strconv.Atoi(style[len(style)-1:]); err == nil && n >= 1 && n <= 6 {
				lvl = n
			}
			out = append(out, strings.Repeat("#", lvl)+" "+text)
			return
		}
		out = append(out, text)
	}
	for _, p := range b.Paras {
		emit(p)
	}
	for _, t := range b.Tables {
		var tbl []string
		for ri := range t.Rows {
			var cells []string
			for _, c := range t.Rows[ri].Cells {
				var sb []string
				for _, p := range c.Paras {
					for _, run := range p.Runs {
						if v := strings.TrimSpace(run.Text); v != "" {
							sb = append(sb, v)
						}
					}
				}
				cells = append(cells, strings.Join(sb, " "))
			}
			if len(cells) > 0 {
				tbl = append(tbl, "| "+strings.Join(cells, " | ")+" |")
				if ri == 0 {
					sep := make([]string, len(cells))
					for i := range sep {
						sep[i] = "---"
					}
					tbl = append(tbl, "| "+strings.Join(sep, " | ")+" |")
				}
			}
		}
		if len(tbl) > 0 {
			out = append(out, strings.Join(tbl, "\n"))
		}
	}
	if len(out) == 0 {
		return "", errors.New("文档里没有可读的文本")
	}
	return strings.Join(out, "\n\n"), nil
}

func xlsx(path string) (string, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return "", errors.New("无法打开 Excel 文件")
	}
	defer z.Close()

	shared := []string{}
	if f, err := z.Open("xl/sharedStrings.xml"); err == nil {
		type si struct {
			Text []string `xml:"t"`
		}
		type sst struct {
			Items []si `xml:"si"`
		}
		var s sst
		if err := xml.NewDecoder(f).Decode(&s); err == nil {
			for _, it := range s.Items {
				shared = append(shared, strings.Join(it.Text, ""))
			}
		}
		f.Close()
	}

	var sheets []string
	for _, file := range z.File {
		if strings.HasPrefix(file.Name, "xl/worksheets/sheet") && strings.HasSuffix(file.Name, ".xml") {
			sheets = append(sheets, file.Name)
		}
	}
	sort.Strings(sheets)
	if len(sheets) == 0 {
		return "", errors.New("Excel 文件里没有工作表")
	}

	rc, err := z.Open(sheets[0])
	if err != nil {
		return "", errors.New("无法读取工作表")
	}
	defer rc.Close()

	type c struct {
		R  string `xml:"r,attr"`
		T  string `xml:"t,attr"`
		V  string `xml:"v"`
		IS struct {
			Text []string `xml:"t"`
		} `xml:"is"`
	}
	type row struct {
		Cells []c `xml:"c"`
	}
	type sheetData struct {
		Rows []row `xml:"sheetData>row"`
	}
	var sd sheetData
	if err := xml.NewDecoder(rc).Decode(&sd); err != nil {
		return "", fmt.Errorf("解析工作表失败: %w", err)
	}

	// Cells can be sparse when a sheet has merged or blank areas: the "r"
	// attribute (B12) says which column a value belongs to, so place each
	// value there instead of packing them left to right.
	var grid [][]string
	width := 0
	for _, r := range sd.Rows {
		var cells []string
		for _, cell := range r.Cells {
			v := cell.V
			if cell.T == "s" {
				if idx, err := strconv.Atoi(cell.V); err == nil && idx >= 0 && idx < len(shared) {
					v = shared[idx]
				}
			} else if cell.T == "inlineStr" {
				v = strings.Join(cell.IS.Text, "")
			}
			col := colOf(cell.R)
			if col < 0 {
				col = len(cells)
			}
			for len(cells) < col {
				cells = append(cells, "")
			}
			if col < len(cells) {
				if cells[col] == "" {
					cells[col] = oneLine(v)
				} else {
					cells[col] += " " + oneLine(v)
				}
			} else {
				cells = append(cells, oneLine(v))
			}
		}
		if strings.TrimSpace(strings.Join(cells, "")) == "" {
			continue
		}
		if len(cells) > width {
			width = len(cells)
		}
		grid = append(grid, cells)
	}
	if len(grid) == 0 {
		return "", errors.New("工作表是空的")
	}
	if width > 60 {
		width = 60
	}
	var out []string
	for i, cells := range grid {
		for len(cells) < width {
			cells = append(cells, "")
		}
		if len(cells) > width {
			cells = cells[:width]
		}
		out = append(out, "| "+strings.Join(cells, " | ")+" |")
		if i == 0 {
			sep := make([]string, width)
			for j := range sep {
				sep[j] = "---"
			}
			out = append(out, "| "+strings.Join(sep, " | ")+" |")
		}
	}
	head := "## " + strings.TrimSuffix(filepath.Base(sheets[0]), ".xml") + "（只显示第一张表）"
	return head + "\n\n" + strings.Join(out, "\n"), nil
}

func pptx(path string) (string, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return "", errors.New("无法打开 PowerPoint 文件")
	}
	defer z.Close()

	var slides []string
	for _, f := range z.File {
		if strings.HasPrefix(f.Name, "ppt/slides/slide") && strings.HasSuffix(f.Name, ".xml") {
			slides = append(slides, f.Name)
		}
	}
	sort.Strings(slides)
	if len(slides) == 0 {
		return "", errors.New("幻灯片文件是空的")
	}

	var out []string
	for i, name := range slides {
		rc, err := z.Open(name)
		if err != nil {
			continue
		}
		type span struct {
			Text []string `xml:"t"`
		}
		type para struct {
			Spans []span `xml:"r"`
		}
		type frame struct {
			Paras []para `xml:"p"`
		}
		var slide struct {
			Frames []frame `xml:"cSld>spTree>sp>txBody"`
		}
		if err := xml.NewDecoder(rc).Decode(&slide); err != nil {
			rc.Close()
			continue
		}
		tf := slide.Frames
		rc.Close()

		var lines []string
		for _, fr := range tf {
			for _, p := range fr.Paras {
				var sb strings.Builder
				for _, sp := range p.Spans {
					sb.WriteString(strings.Join(sp.Text, ""))
				}
				if t := strings.TrimSpace(sb.String()); t != "" && hasWord(t) {
					lines = append(lines, t)
				}
			}
		}
		if len(lines) == 0 {
			continue
		}
		out = append(out, fmt.Sprintf("## 第 %d 页\n\n%s", i+1, strings.Join(lines, "\n\n")))
	}
	if len(out) == 0 {
		return "", errors.New("幻灯片里没有文字")
	}
	return strings.Join(out, "\n\n"), nil
}

func readFile(path string) ([]byte, error) {
	f, err := openFile(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, 4<<20))
}

// colOf turns a cell reference like "BC12" into a zero-based column number.
func colOf(ref string) int {
	col := 0
	for i := 0; i < len(ref); i++ {
		ch := ref[i]
		if ch < 'A' || ch > 'Z' {
			break
		}
		col = col*26 + int(ch-'A'+1)
	}
	return col - 1
}

// hasWord reports whether text carries anything readable: a letter, a digit
// or an ideograph. Presentations are full of decorative glyphs (●, ▶, ■) in
// their own text boxes, and those are noise in a text-only preview.
func hasWord(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return true
		}
	}
	return false
}
