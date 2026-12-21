package doc

import (
	"strings"
	"testing"
)

func TestDocxOutline(t *testing.T) {
	path := build(t, "o.docx", map[string]string{
		"word/document.xml": `<?xml version="1.0" encoding="UTF-8"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>
<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>总则</w:t></w:r></w:p>
<w:p><w:r><w:t>正文一段，不算标题。</w:t></w:r></w:p>
<w:p><w:pPr><w:pStyle w:val="Heading2"/></w:pPr><w:r><w:t>范围</w:t></w:r></w:p>
<w:p><w:pPr><w:outlineLvl w:val="2"/></w:pPr><w:r><w:t>术语</w:t></w:r></w:p>
</w:body></w:document>`,
	})
	items, err := Outline(path)
	if err != nil {
		t.Fatalf("Outline: %v", err)
	}
	want := []Entry{{Level: 1, Text: "总则"}, {Level: 2, Text: "范围"}, {Level: 3, Text: "术语"}}
	if len(items) != len(want) {
		t.Fatalf("got %d entries: %+v", len(items), items)
	}
	for i, w := range want {
		if items[i] != w {
			t.Fatalf("entry %d = %+v, want %+v", i, items[i], w)
		}
	}
}

func TestPptxOutlineIsNumericOrder(t *testing.T) {
	slide := func(title string) string {
		return `<?xml version="1.0" encoding="UTF-8"?>
<p:sld xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><p:cSld><p:spTree><p:sp><p:txBody>
<a:p><a:r><a:t>` + title + `</a:t></a:r></a:p></p:txBody></p:sp></p:spTree></p:cSld></p:sld>`
	}
	path := build(t, "o.pptx", map[string]string{
		"ppt/slides/slide10.xml": slide("第十页"),
		"ppt/slides/slide2.xml":  slide("第二页"),
		"ppt/slides/slide1.xml":  slide("第一页"),
	})
	items, err := Outline(path)
	if err != nil {
		t.Fatalf("Outline: %v", err)
	}
	var texts []string
	for _, it := range items {
		texts = append(texts, it.Text)
	}
	if got := strings.Join(texts, ","); got != "第一页,第二页,第十页" {
		t.Fatalf("slide order = %q", got)
	}
	if items[2].Note != "第 3 页" {
		t.Fatalf("note = %q", items[2].Note)
	}
}

func TestXlsxOutlineSheets(t *testing.T) {
	path := build(t, "o.xlsx", map[string]string{
		"xl/workbook.xml": `<?xml version="1.0" encoding="UTF-8"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheets>
<sheet name="台账" sheetId="1"/><sheet name="汇总" sheetId="2"/>
</sheets></workbook>`,
	})
	items, err := Outline(path)
	if err != nil {
		t.Fatalf("Outline: %v", err)
	}
	if len(items) != 2 || items[0].Text != "台账" || items[1].Text != "汇总" {
		t.Fatalf("sheets = %+v", items)
	}
	if items[1].Note != "第 2 张表" {
		t.Fatalf("note = %q", items[1].Note)
	}
}

func TestNumberedHeadingFallback(t *testing.T) {
	if lv := numberedLevel("1. 概述"); lv != 1 {
		t.Fatalf("level = %d", lv)
	}
	if lv := numberedLevel("1.2.3 数据结构"); lv != 3 {
		t.Fatalf("level = %d", lv)
	}
	if lv := numberedLevel("1.2.3数据结构"); lv != 3 {
		t.Fatalf("glued number level = %d", lv)
	}
	if lv := numberedLevel("4.1通信协议6"); lv != 2 {
		t.Fatalf("toc line level = %d", lv)
	}
	if lv := numberedLevel("2026-12-21 14:40:41 发布"); lv != 0 {
		t.Fatalf("date line level = %d", lv)
	}
	if lv := numberedLevel("3 个接口已经联调完成。"); lv != 0 {
		t.Fatalf("sentence level = %d", lv)
	}
	if lv := numberedLevel("这是一段普通正文。"); lv != 0 {
		t.Fatalf("plain text level = %d", lv)
	}
}
