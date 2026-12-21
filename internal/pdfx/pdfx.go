// Package pdfx is a small, dependency-free PDF reader: enough of the format to
// list pages and pull their text out, which is what a knowledge base needs for
// previewing and searching. It is not a renderer.
package pdfx

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Object is one PDF object: nil, bool, float64, string, Name, Dict, Array or
// Ref, plus *Stream for a stream object.
type Object interface{}

// Name is a PDF name such as /Type or /Page.
type Name string

// Dict is a PDF dictionary.
type Dict map[string]Object

// Array is a PDF array.
type Array []Object

// Ref is an indirect reference.
type Ref struct {
	Num int
	Gen int
}

// Stream is an object with a dictionary and raw bytes.
type Stream struct {
	Dict Dict
	Raw  []byte
}

// Page is one page: its index and the box it is drawn in.
type Page struct {
	Number int
	Width  float64
	Height float64
	dict   Dict
}

// Document is an opened PDF.
type Document struct {
	objects map[int]Object
	Pages   []Page
	root    Dict
	trailer Dict
	title   string
}

// Open reads a PDF into memory.
func Open(path string) (*Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	d := &Document{objects: map[int]Object{}}
	if err := d.scan(data); err != nil {
		return nil, err
	}
	d.expandObjectStreams()
	if err := d.buildPages(); err != nil {
		return nil, err
	}
	infoObj := d.root["Info"]
	if infoObj == nil && d.trailer != nil {
		infoObj = d.trailer["Info"]
	}
	if info, ok := d.resolve(infoObj).(Dict); ok {
		if t, ok := d.resolve(info["Title"]).(string); ok {
			d.title = t
		}
	}
	if d.title == "" && d.trailer != nil {
		if t, ok := d.resolve(d.trailer["Title"]).(string); ok {
			d.title = t
		}
	}
	return d, nil
}

// PageCount reports how many pages the document has.
func (d *Document) PageCount() int { return len(d.Pages) }

// Title is the document's /Title, when it has one.
func (d *Document) Title() string { return d.title }

// scan finds every "N G obj" in the file and parses it, ignoring the cross
// reference table: broken files and incremental updates still read.
func (d *Document) scan(data []byte) error {
	if !bytes.Contains(data[:min(len(data), 1024)], []byte("%PDF")) {
		return errors.New("不是有效的 PDF 文件")
	}
	i := 0
	for {
		idx := bytes.Index(data[i:], []byte(" obj"))
		if idx < 0 {
			break
		}
		end := i + idx
		// walk back over "N G"
		j := end - 1
		for j >= 0 && isSpace(data[j]) {
			j--
		}
		genEnd := j + 1
		for j >= 0 && isDigit(data[j]) {
			j--
		}
		for j >= 0 && isSpace(data[j]) {
			j--
		}
		numEnd := j + 1
		for j >= 0 && isDigit(data[j]) {
			j--
		}
		numStart := j + 1
		if numStart >= numEnd {
			i = end + 4
			continue
		}
		num, err := strconv.Atoi(string(data[numStart:numEnd]))
		if err != nil || num < 0 {
			i = end + 4
			continue
		}
		gen, _ := strconv.Atoi(string(data[j+1 : genEnd]))
		p := newParser(data, end+4)
		obj, err := p.parseObject()
		if err != nil {
			i = end + 4
			continue
		}
		if sd, ok := obj.(Dict); ok {
			if raw, err := p.parseStream(sd); err == nil && raw != nil {
				obj = raw
			}
		}
		if _, exists := d.objects[num]; !exists || isUpdate(data, numStart) {
			d.objects[num] = obj
		}
		_ = gen
		i = p.pos
	}
	// trailer: /Root names the catalog
	if idx := bytes.LastIndex(data, []byte("trailer")); idx >= 0 {
		p := newParser(data, idx+7)
		if td, err := p.parseObject(); err == nil {
			if m, ok := td.(Dict); ok {
				d.trailer = m
				if ref, ok := m["Root"].(Ref); ok {
					if cat, ok := d.objects[ref.Num].(Dict); ok {
						d.root = cat
					}
				}
			}
		}
	}
	if d.root == nil {
		for _, obj := range d.objects {
			if m, ok := obj.(Dict); ok {
				if ref, ok := m["Root"].(Ref); ok {
					if cat, ok := d.objects[ref.Num].(Dict); ok {
						d.root = cat
						break
					}
				}
			}
		}
	}
	if d.root == nil {
		// find a catalog object
		for _, obj := range d.objects {
			if m, ok := obj.(Dict); ok {
				if n, _ := m["Type"].(Name); n == "Catalog" {
					d.root = m
					break
				}
			}
		}
	}
	return nil
}

func isUpdate(data []byte, start int) bool { return true }

// expandObjectStreams unpacks /Type /ObjStm containers, whose members are
// invisible to the byte scan.
func (d *Document) expandObjectStreams() {
	for _, obj := range d.objects {
		st, ok := obj.(*Stream)
		if !ok {
			continue
		}
		if t, _ := st.Dict["Type"].(Name); t != "ObjStm" {
			continue
		}
		data, err := d.decodeStream(st)
		if err != nil {
			continue
		}
		count := int(number(d.resolve(st.Dict["N"])))
		first := int(number(d.resolve(st.Dict["First"])))
		p := newParser(data, 0)
		nums := make([]int, 0, count)
		offs := make([]int, 0, count)
		for i := 0; i < count*2; i++ {
			tok, err := p.next()
			if err != nil {
				break
			}
			n, _ := strconv.Atoi(tok)
			if i%2 == 0 {
				nums = append(nums, n)
			} else {
				offs = append(offs, n)
			}
		}
		for i := range nums {
			if _, exists := d.objects[nums[i]]; exists {
				continue
			}
			if i >= len(offs) {
				break
			}
			q := newParser(data, first+offs[i])
			if v, err := q.parseObject(); err == nil {
				d.objects[nums[i]] = v
			}
		}
	}
}

// buildPages walks the page tree.
func (d *Document) buildPages() error {
	if d.root == nil {
		return errors.New("找不到 PDF 目录对象")
	}
	seen := map[int]bool{}
	var walk func(obj Object, depth int)
	walk = func(obj Object, depth int) {
		if depth > 64 {
			return
		}
		if ref, ok := obj.(Ref); ok {
			if seen[ref.Num] {
				return
			}
			seen[ref.Num] = true
		}
		m, ok := d.resolve(obj).(Dict)
		if !ok {
			return
		}
		switch t, _ := m["Type"].(Name); {
		case t == "Page":
			w, h := boxSize(d.resolve(m["MediaBox"]))
			d.Pages = append(d.Pages, Page{Number: len(d.Pages) + 1, Width: w, Height: h, dict: m})
		case m["Kids"] != nil:
			if kids, ok := d.resolve(m["Kids"]).(Array); ok {
				for _, k := range kids {
					walk(k, depth+1)
				}
			}
		}
	}
	walk(d.root["Pages"], 0)
	if len(d.Pages) == 0 {
		return errors.New("PDF 里没有页面")
	}
	return nil
}

func boxSize(obj Object) (float64, float64) {
	arr, ok := obj.(Array)
	if !ok || len(arr) < 4 {
		return 595, 842 // A4 fallback
	}
	x0, y0 := number(arr[0]), number(arr[1])
	x1, y1 := number(arr[2]), number(arr[3])
	w, h := x1-x0, y1-y0
	if w < 0 {
		w = -w
	}
	if h < 0 {
		h = -h
	}
	if w == 0 || h == 0 {
		return 595, 842
	}
	return w, h
}

// resolve follows indirect references.
func (d *Document) resolve(obj Object) Object {
	for i := 0; i < 32; i++ {
		ref, ok := obj.(Ref)
		if !ok {
			return obj
		}
		next, ok := d.objects[ref.Num]
		if !ok {
			return nil
		}
		obj = next
	}
	return nil
}

func number(obj Object) float64 {
	if v, ok := obj.(float64); ok {
		return v
	}
	if s, ok := obj.(string); ok {
		f, _ := strconv.ParseFloat(s, 64)
		return f
	}
	return 0
}

// decodeStream applies the stream's filters.
func (d *Document) decodeStream(st *Stream) ([]byte, error) {
	filter := d.resolve(st.Dict["Filter"])
	applyFlate := func(src []byte) ([]byte, error) {
		zr, err := zlib.NewReader(bytes.NewReader(src))
		if err != nil {
			return nil, err
		}
		defer zr.Close()
		return io.ReadAll(io.LimitReader(zr, 64<<20))
	}
	switch f := filter.(type) {
	case nil:
		return st.Raw, nil
	case Name:
		switch f {
		case "FlateDecode", "Fl":
			return applyFlate(st.Raw)
		}
	case Array:
		data := st.Raw
		for _, one := range f {
			name, _ := d.resolve(one).(Name)
			if name == "FlateDecode" || name == "Fl" {
				out, err := applyFlate(data)
				if err != nil {
					return nil, err
				}
				data = out
				continue
			}
			return nil, fmt.Errorf("不支持的 PDF 过滤器 %s", name)
		}
		return data, nil
	}
	return nil, errors.New("不支持的 PDF 过滤器")
}

// PageText returns the text of one page, one line per text-showing operator
// group, in reading order as the content stream lays it out.
func (d *Document) PageText(page int) (string, error) {
	if page < 1 || page > len(d.Pages) {
		return "", errors.New("页码超出范围")
	}
	p := d.Pages[page-1]
	contents := d.resolve(p.dict["Contents"])
	var data []byte
	switch c := contents.(type) {
	case *Stream:
		b, err := d.decodeStream(c)
		if err != nil {
			return "", err
		}
		data = b
	case Array:
		for _, item := range c {
			if st, ok := d.resolve(item).(*Stream); ok {
				if b, err := d.decodeStream(st); err == nil {
					data = append(data, b...)
					data = append(data, '\n')
				}
			}
		}
	default:
		return "", errors.New("这一页没有内容流")
	}
	fonts := d.pageFonts(p.dict)
	return extractText(data, fonts), nil
}

// pageFonts binds the page's resource names to the encodings they show text in.
func (d *Document) pageFonts(page Dict) map[string]*fontMap {
	out := map[string]*fontMap{}
	res, _ := d.resolve(page["Resources"]).(Dict)
	if res == nil {
		return out
	}
	fonts, _ := d.resolve(res["Font"]).(Dict)
	for name, ref := range fonts {
		fd, _ := d.resolve(ref).(Dict)
		if fd == nil {
			continue
		}
		fm := &fontMap{twoByte: false}
		if sub, _ := d.resolve(fd["Subtype"]).(Name); sub == "Type0" {
			fm.twoByte = true
		}
		if tu, ok := d.resolve(fd["ToUnicode"]).(*Stream); ok {
			if data, err := d.decodeStream(tu); err == nil {
				fm.codes = parseCMap(data)
			}
		}
		out[name] = fm
	}
	return out
}

// fontMap turns the bytes of a shown string into Unicode.
type fontMap struct {
	twoByte bool
	codes   map[int]string
}

func (f *fontMap) decode(b []byte) string {
	var sb strings.Builder
	step := 1
	if f.twoByte {
		step = 2
	}
	for i := 0; i+step <= len(b); i += step {
		code := int(b[i])
		if step == 2 {
			code = int(b[i])<<8 | int(b[i+1])
		}
		if f.codes != nil {
			if s, ok := f.codes[code]; ok {
				sb.WriteString(s)
				continue
			}
		}
		if step == 1 && code >= 32 {
			sb.WriteRune(rune(cp1252[code]))
		}
	}
	return sb.String()
}

// cp1252 maps the bytes a simple PDF font usually shows.
var cp1252 = func() [256]rune {
	var t [256]rune
	for i := 0; i < 256; i++ {
		t[i] = rune(i)
	}
	for i, r := range []rune{
		'€', '\u0081', '‚', 'ƒ', '„', '…', '†', '‡', 'ˆ', '‰', 'Š', '‹', 'Œ', '\u008d', 'Ž', '\u008f',
		'\u0090', '‘', '’', '“', '”', '•', '–', '—', '˜', '™', 'š', '›', 'œ', '\u009d', 'ž', 'Ÿ',
	} {
		t[0x80+i] = r
	}
	return t
}()

// parseCMap reads the bfchar and bfrange blocks of a ToUnicode CMap.
func parseCMap(data []byte) map[int]string {
	out := map[int]string{}
	tokens := cmapTokens(string(data))

	hexOf := func(tok string) (int, bool) {
		tok = strings.TrimSpace(tok)
		if !strings.HasPrefix(tok, "<") || !strings.HasSuffix(tok, ">") {
			return 0, false
		}
		v, err := strconv.ParseInt(strings.Trim(tok, "<>"), 16, 32)
		if err != nil {
			return 0, false
		}
		return int(v), true
	}
	utf16Of := func(tok string) string {
		tok = strings.TrimSpace(tok)
		if !strings.HasPrefix(tok, "<") || !strings.HasSuffix(tok, ">") {
			return ""
		}
		raw := strings.Trim(tok, "<>")
		var rs []rune
		for i := 0; i+4 <= len(raw); i += 4 {
			v, err := strconv.ParseInt(raw[i:i+4], 16, 32)
			if err != nil {
				return ""
			}
			rs = append(rs, rune(v))
		}
		if len(raw)%4 == 2 {
			if v, err := strconv.ParseInt(raw[len(raw)-2:], 16, 32); err == nil {
				rs = append(rs, rune(v))
			}
		}
		return string(rs)
	}

	section := func(name string) string {
		i := strings.Index(strings.ToLower(string(data)), "begin"+name)
		if i < 0 {
			return ""
		}
		rest := string(data)[i:]
		j := strings.Index(strings.ToLower(rest), "end"+name)
		if j < 0 {
			return ""
		}
		return rest[:j]
	}

	// bfchar: pairs of <src> <dst>
	charTokens := cmapTokens(section("bfchar"))
	for i := 0; i+1 < len(charTokens); i += 2 {
		code, ok := hexOf(charTokens[i])
		if !ok {
			continue
		}
		if u := utf16Of(charTokens[i+1]); u != "" {
			out[code] = u
		}
	}

	// bfrange: <lo> <hi> <dstStart>, or <lo> <hi> [ <d1> <d2> ... ]
	// The array form is what many subset CJK fonts use.
	rangeBody := section("bfrange")
	arrTokens := braceTokens(rangeBody)
	for i := 0; i < len(arrTokens); i++ {
		if arrTokens[i] != "[" {
			continue
		}
		// the two codes sit before the bracket
		if i < 2 {
			continue
		}
		lo, ok1 := hexOf(arrTokens[i-2])
		hi, ok2 := hexOf(arrTokens[i-1])
		if !ok1 || !ok2 || hi < lo {
			continue
		}
		k := i + 1
		for c := lo; c <= hi && k < len(arrTokens) && arrTokens[k] != "]"; c++ {
			if u := utf16Of(arrTokens[k]); u != "" {
				out[c] = u
			}
			k++
		}
		i = k
	}

	// the simple form: <lo> <hi> <dstStart>
	plain := cmapTokens(rangeBody)
	for i := 0; i+2 < len(plain); i += 3 {
		lo, ok1 := hexOf(plain[i])
		hi, ok2 := hexOf(plain[i+1])
		if !ok1 || !ok2 || hi < lo || hi-lo > 65535 {
			continue
		}
		start := utf16Of(plain[i+2])
		if start == "" {
			continue
		}
		rs := []rune(start)
		base := rs[len(rs)-1]
		for c := lo; c <= hi; c++ {
			out[c] = string(append(rs[:len(rs)-1:len(rs)-1], base+rune(c-lo)))
		}
	}
	_ = tokens
	return out
}

// braceTokens splits a section into <hex> tokens and [ ] markers, keeping the
// order, so the array form of bfrange can be read.
func braceTokens(s string) []string {
	var out []string
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '<':
			if i+1 < len(s) && s[i+1] == '<' {
				i++
				continue
			}
			j := strings.IndexByte(s[i:], '>')
			if j < 0 {
				return out
			}
			out = append(out, s[i:i+j+1])
			i += j
		case '[':
			out = append(out, "[")
		case ']':
			out = append(out, "]")
		}
	}
	return out
}

// cmapTokens lists the <hex> and [array] tokens of a CMap section in order.
func cmapTokens(s string) []string {
	var out []string
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '<':
			if i+1 < len(s) && s[i+1] == '<' {
				continue
			}
			j := strings.IndexByte(s[i:], '>')
			if j < 0 {
				return out
			}
			out = append(out, s[i:i+j+1])
			i += j
		case '[':
			j := strings.IndexByte(s[i:], ']')
			if j < 0 {
				return out
			}
			inner := s[i+1 : i+j]
			out = append(out, cmapTokens(inner)...)
			i += j
		}
	}
	return out
}

// extractText walks a content stream and gathers the shown text.
func extractText(data []byte, fonts map[string]*fontMap) string {
	p := newParser(data, 0)
	var out strings.Builder
	var font *fontMap
	var lastY, lastX float64
	firstOnLine := true

	writeText := func(s string) {
		if s == "" {
			return
		}
		if !firstOnLine {
			out.WriteString(" ")
		}
		out.WriteString(s)
		firstOnLine = false
	}
	newline := func() {
		if !firstOnLine {
			out.WriteString("\n")
			firstOnLine = true
		}
	}

	for {
		tok, err := p.next()
		if err != nil {
			break
		}
		if tok == "" {
			continue
		}
		switch tok {
		case "BT":
			lastX, lastY = 0, 0
			newline()
		case "ET":
			newline()
		case "Tf":
			// name size Tf — the name was consumed as the previous operand
			if n := len(p.operands); n >= 2 {
				if name, ok := p.operands[n-2].(Name); ok {
					font = fonts[string(name)]
				}
			}
		case "Td", "TD":
			if n := len(p.operands); n >= 2 {
				dx, dy := number(p.operands[n-2]), number(p.operands[n-1])
				if dy != 0 {
					newline()
				} else if dx > 12 && !firstOnLine {
					out.WriteString(" ")
				}
				lastX += dx
				lastY += dy
			}
		case "Tm":
			if n := len(p.operands); n >= 6 {
				x, y := number(p.operands[n-2]), number(p.operands[n-1])
				if y != lastY {
					newline()
				}
				lastX, lastY = x, y
			}
		case "T*":
			newline()
		case "Tj":
			if n := len(p.operands); n >= 1 {
				if s, ok := p.operands[n-1].(string); ok {
					writeText(decodeWith(font, s))
				}
			}
		case "TJ":
			if n := len(p.operands); n >= 1 {
				if arr, ok := p.operands[n-1].(Array); ok {
					var sb strings.Builder
					for _, item := range arr {
						switch v := item.(type) {
						case string:
							sb.WriteString(decodeWith(font, v))
						case float64:
							if v < -180 {
								sb.WriteString(" ")
							}
						}
					}
					writeText(sb.String())
				}
			}
		case "'":
			newline()
			if n := len(p.operands); n >= 1 {
				if s, ok := p.operands[n-1].(string); ok {
					writeText(decodeWith(font, s))
				}
			}
		case "\"":
			newline()
			if n := len(p.operands); n >= 1 {
				if s, ok := p.operands[n-1].(string); ok {
					writeText(decodeWith(font, s))
				}
			}
		}
	}
	return strings.TrimSpace(out.String())
}

// isOperator reports whether tok is a content stream operator word.
func isOperator(tok string) bool {
	if tok == "" {
		return false
	}
	for i := 0; i < len(tok); i++ {
		c := tok[i]
		if !(c >= 'A' && c <= 'Z') && !(c >= 'a' && c <= 'z') && c != '*' && c != 0x27 && c != '"' {
			return false
		}
	}
	return true
}

func decodeWith(f *fontMap, s string) string {
	if f == nil {
		var sb strings.Builder
		for i := 0; i < len(s); i++ {
			if s[i] >= 32 {
				sb.WriteRune(rune(cp1252[s[i]]))
			}
		}
		return sb.String()
	}
	return f.decode([]byte(s))
}

// sortRefs is used by tests and callers that keep references ordered.
func sortRefs(refs []Ref) []Ref {
	sort.Slice(refs, func(i, j int) bool { return refs[i].Num < refs[j].Num })
	return refs
}
