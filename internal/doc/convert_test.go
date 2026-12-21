package doc

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// build writes a zip whose members are the given name→content pairs.
func build(t *testing.T, name string, files map[string]string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z := zip.NewWriter(f)
	for member, body := range files {
		w, err := z.Create(member)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDocxExtraction(t *testing.T) {
	path := build(t, "a.docx", map[string]string{
		"word/document.xml": `<?xml version="1.0" encoding="UTF-8"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>
<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>季度汇报</w:t></w:r></w:p>
<w:p><w:r><w:t>第一段</w:t></w:r><w:r><w:t>与第二段</w:t></w:r></w:p>
<w:tbl>
  <w:tr><w:tc><w:p><w:r><w:t>指标</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>数值</w:t></w:r></w:p></w:tc></w:tr>
  <w:tr><w:tc><w:p><w:r><w:t>启动</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>0.2 秒</w:t></w:r></w:p></w:tc></w:tr>
</w:tbl>
</w:body></w:document>`,
	})
	text, err := Convert(path)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	for _, want := range []string{"# 季度汇报", "第一段与第二段", "| 指标 | 数值 |", "| 启动 | 0.2 秒 |"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in:\n%s", want, text)
		}
	}
}

func TestXlsxExtraction(t *testing.T) {
	path := build(t, "a.xlsx", map[string]string{
		"xl/sharedStrings.xml": `<?xml version="1.0" encoding="UTF-8"?>
<sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
  <si><t>名称</t></si><si><t>数量</t></si><si><t>苹果</t></si>
</sst>`,
		"xl/worksheets/sheet1.xml": `<?xml version="1.0" encoding="UTF-8"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>
  <row r="1"><c t="s"><v>0</v></c><c t="s"><v>1</v></c></row>
  <row r="2"><c t="s"><v>2</v></c><c><v>42</v></c></row>
</sheetData></worksheet>`,
	})
	text, err := Convert(path)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	for _, want := range []string{"| 名称 | 数量 |", "| 苹果 | 42 |"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in:\n%s", want, text)
		}
	}
}

func TestPptxExtraction(t *testing.T) {
	path := build(t, "a.pptx", map[string]string{
		"ppt/slides/slide1.xml": `<?xml version="1.0" encoding="UTF-8"?>
<p:sld xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main"
       xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">
  <p:cSld><p:spTree><p:sp><p:txBody>
    <a:p><a:r><a:t>封面标题</a:t></a:r></a:p>
    <a:p><a:r><a:t>副标题</a:t></a:r></a:p>
  </p:txBody></p:sp></p:spTree></p:cSld>
</p:sld>`,
	})
	text, err := Convert(path)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	if !strings.Contains(text, "第 1 页") || !strings.Contains(text, "封面标题") {
		t.Fatalf("pptx text = %q", text)
	}
}

func TestPlainTextAndUnsupported(t *testing.T) {
	dir := t.TempDir()
	txt := filepath.Join(dir, "a.txt")
	os.WriteFile(txt, []byte("纯文本内容"), 0o644)
	if text, err := Convert(txt); err != nil || !strings.Contains(text, "纯文本内容") {
		t.Fatalf("plain text = %q, %v", text, err)
	}

	bin := filepath.Join(dir, "a.bin")
	os.WriteFile(bin, []byte{0, 1, 2}, 0o644)
	if _, err := Convert(bin); err == nil {
		t.Fatal("unsupported format returned no error")
	}
}

func TestBrokenDocxReportsError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.docx")
	os.WriteFile(path, []byte("not a zip"), 0o644)
	if _, err := Convert(path); err == nil {
		t.Fatal("broken docx returned no error")
	}
}
