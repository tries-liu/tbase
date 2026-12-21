package pdfx

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// buildPDF writes a small, valid PDF whose content is the given stream.
func buildPDF(t *testing.T, content string, extraObject string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "t.pdf")
	var sb strings.Builder
	sb.WriteString("%PDF-1.4\n")
	objs := map[int]string{
		1: "<< /Type /Catalog /Pages 2 0 R >>",
		2: "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		3: "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] " +
			"/Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>",
		4: fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content),
		5: "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	if extraObject != "" {
		objs[6] = extraObject
	}
	for i := 1; i <= len(objs)+0; i++ {
		body, ok := objs[i]
		if !ok {
			continue
		}
		fmt.Fprintf(&sb, "%d 0 obj\n%s\nendobj\n", i, body)
	}
	sb.WriteString("trailer\n<< /Root 1 0 R /Title (测试文档) >>\n%%EOF\n")
	if err := os.WriteFile(path, []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestOpenAndPageText(t *testing.T) {
	path := buildPDF(t, "BT /F1 24 Tf 72 720 Td (Hello tbase) Tj ET", "")
	doc, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if doc.PageCount() != 1 {
		t.Fatalf("PageCount = %d", doc.PageCount())
	}
	text, err := doc.PageText(1)
	if err != nil {
		t.Fatalf("PageText: %v", err)
	}
	if !strings.Contains(text, "Hello tbase") {
		t.Fatalf("PageText = %q", text)
	}
	if doc.Title() != "测试文档" {
		t.Fatalf("Title = %q", doc.Title())
	}
	if p := doc.Pages[0]; p.Width != 595 || p.Height != 842 {
		t.Fatalf("page box = %vx%v", p.Width, p.Height)
	}
}

func TestTextLinesAndArrayShow(t *testing.T) {
	content := "BT /F1 12 Tf 72 720 Td (First line) Tj 0 -18 Td (Second line) Tj " +
		"[ (Third) -300 (line) ] TJ ET"
	doc, err := Open(buildPDF(t, content, ""))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	text, err := doc.PageText(1)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"First line", "Second line", "Third", "line"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in %q", want, text)
		}
	}
	if strings.Count(text, "\n") < 1 {
		t.Fatalf("expected line breaks, got %q", text)
	}
}

func TestPageOutOfRange(t *testing.T) {
	doc, err := Open(buildPDF(t, "BT /F1 12 Tf (x) Tj ET", ""))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.PageText(0); err == nil {
		t.Fatal("page 0 should fail")
	}
	if _, err := doc.PageText(99); err == nil {
		t.Fatal("page 99 should fail")
	}
}

func TestNotAPDF(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.pdf")
	os.WriteFile(path, []byte("hello"), 0o644)
	if _, err := Open(path); err == nil {
		t.Fatal("opening a non-PDF should fail")
	}
}

func TestParseCMapBfcharAndBfrange(t *testing.T) {
	cmap := `
/CIDInit /ProcSet findresource begin
12 dict begin
begincmap
1 begincodespacerange
<0000> <FFFF>
endcodespacerange
2 beginbfchar
<0001> <4E2D>
<0002> <6587>
endbfchar
1 beginbfrange
<0003> <0005> <0041>
endbfrange
endcmap
`
	codes := parseCMap([]byte(cmap))
	if codes[0x01] != "中" || codes[0x02] != "文" {
		t.Fatalf("bfchar = %q %q", codes[0x01], codes[0x02])
	}
	if codes[0x03] != "A" || codes[0x05] != "C" {
		t.Fatalf("bfrange = %q %q", codes[0x03], codes[0x05])
	}
}

func TestUnicodeTextThroughCMap(t *testing.T) {
	// A Type0 font whose ToUnicode maps 0x0001..0x0002 to 中文.
	cmap := "/CIDInit /ProcSet findresource begin begincmap 1 beginbfchar <0001> <4E2D> <0002> <6587> endbfchar endcmap"
	doc := &Document{objects: map[int]Object{
		1: Dict{"Type": Name("Catalog"), "Pages": Ref{Num: 2}},
		2: Dict{"Type": Name("Pages"), "Kids": Array{Ref{Num: 3}}, "Count": 1.0},
		3: Dict{"Type": Name("Page"), "MediaBox": Array{0.0, 0.0, 595.0, 842.0},
			"Resources": Dict{"Font": Dict{"F1": Ref{Num: 5}}},
			"Contents":  Ref{Num: 4}},
		4: &Stream{Dict: Dict{}, Raw: []byte("BT /F1 12 Tf 72 700 Td <00010002> Tj ET")},
		5: Dict{"Type": Name("Font"), "Subtype": Name("Type0"),
			"ToUnicode": Ref{Num: 6}},
		6: &Stream{Dict: Dict{}, Raw: []byte(cmap)},
	}}
	doc.root, _ = doc.objects[1].(Dict)
	if err := doc.buildPages(); err != nil {
		t.Fatal(err)
	}
	text, err := doc.PageText(1)
	if err != nil {
		t.Fatal(err)
	}
	if text != "中文" {
		t.Fatalf("PageText = %q, want 中文", text)
	}
}
