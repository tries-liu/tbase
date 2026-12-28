package store

import (
	"archive/zip"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// newWS builds a plain workspace in a temp dir.
func newWS(t *testing.T, encrypted bool) *Workspace {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "kb")
	ws, err := Create(dir, "测试库", "pw123456", encrypted)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	return ws
}

func TestCreateAndUnlock(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "kb")
	if _, err := Create(dir, "库", "secret", false); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, metaFile)); err != nil {
		t.Fatalf("tbase.json missing: %v", err)
	}

	ws, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := ws.Unlock("wrong"); err == nil {
		t.Fatal("Unlock accepted the wrong password")
	}
	if err := ws.Unlock("secret"); err != nil {
		t.Fatalf("Unlock: %v", err)
	}
	if !ws.Unlocked() {
		t.Fatal("Unlocked() false after a good password")
	}
}

func TestEmptyPasswordRejected(t *testing.T) {
	if _, err := Create(filepath.Join(t.TempDir(), "kb"), "库", "  ", false); err == nil {
		t.Fatal("Create accepted an empty password")
	}
}

func TestNoteRoundTripPlainAndEncrypted(t *testing.T) {
	for _, encrypted := range []bool{false, true} {
		ws := newWS(t, encrypted)
		rel, err := ws.CreateNote("", "笔记甲")
		if err != nil {
			t.Fatalf("CreateNote: %v", err)
		}
		body := "# 标题\n\n正文 **粗体**\n"
		if err := ws.WriteNote(rel, body); err != nil {
			t.Fatalf("WriteNote: %v", err)
		}
		got, err := ws.ReadNote(rel)
		if err != nil {
			t.Fatalf("ReadNote: %v", err)
		}
		if got != body {
			t.Fatalf("encrypted=%v: round trip mismatch %q", encrypted, got)
		}
		raw, err := os.ReadFile(ws.abs(rel))
		if err != nil {
			t.Fatal(err)
		}
		hasBody := strings.Contains(string(raw), "正文")
		if encrypted && hasBody {
			t.Fatal("encrypted note stored plaintext")
		}
		if !encrypted && !hasBody {
			t.Fatal("plain note stored encrypted")
		}
	}
}

func TestFolderTreeAndNesting(t *testing.T) {
	ws := newWS(t, false)
	a, err := ws.CreateFolder("", "一级")
	if err != nil {
		t.Fatal(err)
	}
	b, err := ws.CreateFolder(a, "二级")
	if err != nil {
		t.Fatal(err)
	}
	n, err := ws.CreateNote(b, "深层笔记")
	if err != nil {
		t.Fatal(err)
	}
	if got := ws.Find(n); got == nil || got.Kind != KindNote {
		t.Fatalf("Find(%q) = %+v", n, got)
	}
	if ParentRel(n) != b {
		t.Fatalf("ParentRel = %q, want %q", ParentRel(n), b)
	}
	folders, notes, _, _ := ws.Counts()
	if folders != 2 || notes != 2 { // two folders, the note and the welcome note
		t.Fatalf("Counts = %d folders, %d notes", folders, notes)
	}
}

func TestRenameMovesMetadata(t *testing.T) {
	ws := newWS(t, false)
	folder, _ := ws.CreateFolder("", "资料")
	rel, _ := ws.CreateNote(folder, "旧名")
	if err := ws.SetIcon(rel, "vi:star"); err != nil {
		t.Fatal(err)
	}
	if err := ws.SetTags(rel, "重要, 项目A"); err != nil {
		t.Fatal(err)
	}

	moved, err := ws.Rename(rel, "新名")
	if err != nil {
		t.Fatalf("Rename: %v", err)
	}
	if moved == rel {
		t.Fatal("Rename kept the same path")
	}
	if icon := ws.Meta.Icons[moved]; icon != "vi:star" {
		t.Fatalf("icon lost: %q", icon)
	}
	if tags := ws.Meta.Tags[moved]; len(tags) != 2 {
		t.Fatalf("tags lost: %v", ws.Meta.Tags)
	}
	if _, ok := ws.Meta.Tags[rel]; ok {
		t.Fatal("stale tag key kept after rename")
	}
}

func TestSplitTags(t *testing.T) {
	cases := map[string][]string{
		"a b":    {"a", "b"},
		"a，b、c":  {"a", "b", "c"},
		"#标签 标签": {"标签"}, // de-duplicated
		"  ":     nil,
		"一个非常非常长的标签超过了二十四个字符的限制用来测试截断逻辑是否生效": {string([]rune("一个非常非常长的标签超过了二十四个字符的限制用来测试截断逻辑是否生效")[:24])},
	}
	for in, want := range cases {
		got := splitTags(in)
		if len(got) != len(want) {
			t.Fatalf("splitTags(%q) = %v, want %v", in, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("splitTags(%q)[%d] = %q, want %q", in, i, got[i], want[i])
			}
		}
	}
}

func TestTagsAndDateFilters(t *testing.T) {
	ws := newWS(t, false)
	rel, _ := ws.CreateNote("", "带标签")
	if err := ws.SetTags(rel, "重要"); err != nil {
		t.Fatal(err)
	}
	ws.Reload()

	if !ws.HasTag(rel, "重要") {
		t.Fatal("HasTag false for a tag just set")
	}
	if ws.HasTag(rel, "不存在") {
		t.Fatal("HasTag true for an unknown tag")
	}
	hits := ws.SearchTagged("", "重要", 50)
	if len(hits) != 1 || hits[0].Rel != rel {
		t.Fatalf("SearchTagged by tag = %+v", hits)
	}

	now := time.Now()
	day := ws.NodesOnDay(now)
	if len(day) == 0 {
		t.Fatal("NodesOnDay found nothing for today")
	}
	if counts := ws.DayCounts(now.Year(), now.Month()); counts[now.Day()] == 0 {
		t.Fatalf("DayCounts has no entry for today: %v", counts)
	}
}

func TestWikiLinkIndex(t *testing.T) {
	ws := newWS(t, false)
	src, _ := ws.CreateNote("", "来源")
	dst, _ := ws.CreateNote("", "目标")
	ws.WriteNote(src, "见 [[目标]] 与 [[不存在的笔记|别名]]。")
	ws.Reload()

	out := ws.Outgoing(src)
	if len(out) != 2 {
		t.Fatalf("Outgoing = %+v", out)
	}
	if out[0].Rel != dst {
		t.Fatalf("link not resolved: %+v", out[0])
	}
	if out[1].Rel != "" || out[1].Alias != "别名" {
		t.Fatalf("alias/unresolved handling wrong: %+v", out[1])
	}

	back := ws.BacklinkHits(dst)
	if len(back) != 1 || back[0].Rel != src || back[0].Line != 1 {
		t.Fatalf("Backlinks = %+v", back)
	}
	// the index must follow an edit
	ws.WriteNote(src, "没有链接了")
	if n := len(ws.BacklinkHits(dst)); n != 0 {
		t.Fatalf("stale backlinks after edit: %d", n)
	}
}

func TestSearchNoteAndTitle(t *testing.T) {
	ws := newWS(t, false)
	rel, _ := ws.CreateNote("", "会议记录")
	ws.WriteNote(rel, "第一行\n第二行提到了关键字\n")

	hits := ws.SearchTagged("关键字", "", 20)
	if len(hits) != 1 || hits[0].Rel != rel || hits[0].Line != 2 {
		t.Fatalf("body search = %+v", hits)
	}
	if hits := ws.SearchTagged("会议", "", 20); len(hits) == 0 {
		t.Fatal("title search found nothing")
	}
	if hits := ws.SearchTagged("", "", 20); len(hits) != 0 {
		t.Fatal("empty query should return nothing")
	}
}

func TestDocumentNodeAndTextSearch(t *testing.T) {
	ws := newWS(t, false)
	docx := filepath.Join(t.TempDir(), "汇报.docx")
	writeTestDocx(t, docx)

	rel, err := ws.CreateDoc("", "季度汇报", docx, true)
	if err != nil {
		t.Fatalf("CreateDoc: %v", err)
	}
	d, err := ws.ReadDoc(rel)
	if err != nil {
		t.Fatalf("ReadDoc: %v", err)
	}
	if d.Kind != "copied" {
		t.Fatalf("kind = %q", d.Kind)
	}
	if _, err := os.Stat(ws.DocPath(d)); err != nil {
		t.Fatalf("copied file missing: %v", err)
	}

	if text := ws.DocText(rel); !strings.Contains(text, "原生渲染") {
		t.Fatalf("DocText = %q", text)
	}
	hits := ws.SearchTagged("原生渲染", "", 20)
	found := false
	for _, h := range hits {
		if h.Rel == rel {
			found = true
		}
	}
	if !found {
		t.Fatalf("document body not searched: %+v", hits)
	}
}

func TestExternalDocumentNotCopied(t *testing.T) {
	ws := newWS(t, false)
	src := filepath.Join(t.TempDir(), "外链.docx")
	writeTestDocx(t, src)
	rel, err := ws.CreateDoc("", "外链", src, false)
	if err != nil {
		t.Fatal(err)
	}
	d, _ := ws.ReadDoc(rel)
	if d.Kind != "external" || d.Path != src {
		t.Fatalf("external doc = %+v", d)
	}
}

func TestOrderPersists(t *testing.T) {
	ws := newWS(t, false)
	a, _ := ws.CreateNote("", "甲")
	b, _ := ws.CreateNote("", "乙")
	parent := ""
	if err := ws.SetOrder(parent, []string{"乙.md", "甲.md", "欢迎使用 tbase.md"}); err != nil {
		t.Fatal(err)
	}
	ws.Reload()
	var names []string
	for _, c := range ws.Tree.Children {
		names = append(names, baseName(c.Rel))
	}
	if len(names) < 2 || names[0] != "乙.md" || names[1] != "甲.md" {
		t.Fatalf("order not applied: %v (%s %s)", names, a, b)
	}
}

func TestDeleteRemovesSubtreeAndMeta(t *testing.T) {
	ws := newWS(t, false)
	f, _ := ws.CreateFolder("", "待删")
	n, _ := ws.CreateNote(f, "子笔记")
	ws.SetTags(n, "临时")

	if err := ws.Delete(f); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if ws.Find(n) != nil {
		t.Fatal("subtree still in the tree")
	}
	if _, ok := ws.Meta.Tags[n]; ok {
		t.Fatal("tag of a deleted node kept")
	}
}

// writeTestDocx writes a minimal OOXML word file with one heading and a table.
func writeTestDocx(t *testing.T, path string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z := zip.NewWriter(f)
	w, _ := z.Create("word/document.xml")
	w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>
<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>测试文档</w:t></w:r></w:p>
<w:p><w:r><w:t>本季度完成了原生渲染改造。</w:t></w:r></w:p>
<w:tbl><w:tr><w:tc><w:p><w:r><w:t>指标</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>数值</w:t></w:r></w:p></w:tc></w:tr></w:tbl>
</w:body></w:document>`))
	z.Close()
}

func TestMoveIntoSubfolderAndBack(t *testing.T) {
	ws := newWS(t, false)
	f, _ := ws.CreateFolder("", "A")
	sub, _ := ws.CreateFolder(f, "B")
	n, _ := ws.CreateNote("", "搬家")

	rel, err := ws.Move(n, sub)
	if err != nil {
		t.Fatalf("Move: %v", err)
	}
	if rel != sub+"/搬家.md" {
		t.Fatalf("moved to %q", rel)
	}
	if _, err := os.Stat(ws.abs(rel)); err != nil {
		t.Fatalf("file not moved: %v", err)
	}
	back, err := ws.Move(rel, "")
	if err != nil {
		t.Fatalf("Move back: %v", err)
	}
	if back != "搬家.md" {
		t.Fatalf("back to %q", back)
	}
}

func TestMoveRejectsOwnSubtree(t *testing.T) {
	ws := newWS(t, false)
	a, _ := ws.CreateFolder("", "A")
	b, _ := ws.CreateFolder(a, "B")
	if _, err := ws.Move(a, b); err == nil {
		t.Fatal("Move accepted a folder into its own subtree")
	}
	if _, err := ws.Move(a, a); err == nil {
		t.Fatal("Move accepted a folder into itself")
	}
}

func TestMoveConflictGetsUniqueName(t *testing.T) {
	ws := newWS(t, false)
	a, _ := ws.CreateFolder("", "A")
	b, _ := ws.CreateFolder("", "B")
	one, _ := ws.CreateNote(a, "同名")
	ws.CreateNote(b, "同名")

	rel, err := ws.Move(one, b)
	if err != nil {
		t.Fatalf("Move: %v", err)
	}
	if rel == b+"/同名.md" {
		t.Fatal("Move overwrote an existing note")
	}
	if !strings.Contains(rel, "同名 (2)") {
		t.Fatalf("unique name expected, got %q", rel)
	}
}

func TestOrderAfterDropBefore(t *testing.T) {
	ws := newWS(t, false)
	a, _ := ws.CreateNote("", "甲")
	b, _ := ws.CreateNote("", "乙")
	c, _ := ws.CreateNote("", "丙")

	// simulate dropping 丙 before 甲
	names := []string{"丙.md", "甲.md", "乙.md", "欢迎使用 tbase.md"}
	if err := ws.SetOrder("", names); err != nil {
		t.Fatal(err)
	}
	ws.Reload()
	var got []string
	for _, n := range ws.Tree.Children {
		got = append(got, baseName(n.Rel))
	}
	want := []string{"丙.md", "甲.md", "乙.md"}
	for i := range want {
		if i >= len(got) || got[i] != want[i] {
			t.Fatalf("order = %v, want prefix %v (%s %s %s)", got, want, a, b, c)
		}
	}
}

func TestEncryptedLinkAndDocPayloads(t *testing.T) {
	ws := newWS(t, true)
	linkRel, err := ws.CreateLink("", "站点", Link{Kind: "url", Target: "https://example.com"})
	if err != nil {
		t.Fatalf("CreateLink: %v", err)
	}
	raw, _ := os.ReadFile(ws.abs(linkRel))
	if strings.Contains(string(raw), "example.com") {
		t.Fatal("encrypted workspace stored a link in plaintext")
	}
	l, err := ws.ReadLink(linkRel)
	if err != nil || l.Target != "https://example.com" {
		t.Fatalf("ReadLink = %+v, %v", l, err)
	}
}

func TestFullWidthWikiBrackets(t *testing.T) {
	ws := newWS(t, false)
	src, _ := ws.CreateNote("", "来源")
	dst, _ := ws.CreateNote("", "目标")
	// a Chinese input method types 【【 instead of [[
	ws.WriteNote(src, "见 【【目标】】")
	ws.Reload()
	back := ws.BacklinkHits(dst)
	if len(back) != 1 || back[0].Rel != src {
		t.Fatalf("full-width link not indexed: %+v", back)
	}
}

func TestMultiTagIntersection(t *testing.T) {
	ws := newWS(t, false)
	a, _ := ws.CreateNote("", "两个都有")
	b, _ := ws.CreateNote("", "只有一个")
	ws.SetTags(a, "重要 项目A")
	ws.SetTags(b, "重要")
	ws.Reload()

	one := ws.SearchTags("", []string{"重要"}, 50)
	if len(one) != 2 {
		t.Fatalf("one tag = %d hits, want 2", len(one))
	}
	both := ws.SearchTags("", []string{"重要", "项目A"}, 50)
	if len(both) != 1 || both[0].Rel != a {
		t.Fatalf("two tags = %+v, want only %q", both, a)
	}
	none := ws.SearchTags("", []string{"重要", "不存在"}, 50)
	if len(none) != 0 {
		t.Fatalf("unknown tag should match nothing, got %+v", none)
	}
	// a single tag still works through the old entry point
	if got := ws.SearchTagged("", "重要", 50); len(got) != 2 {
		t.Fatalf("SearchTagged = %d", len(got))
	}
}

func TestChangePasswordPlain(t *testing.T) {
	ws := newWS(t, false)
	if _, err := ws.CreateNote("", "甲"); err != nil {
		t.Fatal(err)
	}
	if err := ws.ChangePassword("wrong", "new123456"); err == nil {
		t.Fatal("wrong old password was accepted")
	}
	if err := ws.ChangePassword("pw123456", "  "); err == nil {
		t.Fatal("empty new password was accepted")
	}
	if err := ws.ChangePassword("pw123456", "new123456"); err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}
	again, err := Open(ws.Root)
	if err != nil {
		t.Fatal(err)
	}
	if err := again.Unlock("pw123456"); err == nil {
		t.Fatal("old password still unlocks a plain workspace")
	}
	if err := again.Unlock("new123456"); err != nil {
		t.Fatalf("new password: %v", err)
	}
}

func TestChangePasswordEncryptedReencrypts(t *testing.T) {
	ws := newWS(t, true)
	note, err := ws.CreateNote("", "加密笔记")
	if err != nil {
		t.Fatal(err)
	}
	if err := ws.WriteNote(note, "# 秘密\n\n只有新密码能读。\n"); err != nil {
		t.Fatal(err)
	}
	link, err := ws.CreateLink("", "外链", Link{Kind: "url", Target: "https://example.com"})
	if err != nil {
		t.Fatal(err)
	}

	if err := ws.ChangePassword("pw123456", "new123456"); err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}

	again, err := Open(ws.Root)
	if err != nil {
		t.Fatal(err)
	}
	if err := again.Unlock("pw123456"); err == nil {
		t.Fatal("old password still unlocks after re-encryption")
	}
	if err := again.Unlock("new123456"); err != nil {
		t.Fatalf("new password: %v", err)
	}
	body, err := again.ReadNote(note)
	if err != nil {
		t.Fatalf("ReadNote after rekey: %v", err)
	}
	if !strings.Contains(body, "只有新密码能读") {
		t.Fatalf("note content lost: %q", body)
	}
	l, err := again.ReadLink(link)
	if err != nil {
		t.Fatalf("ReadLink after rekey: %v", err)
	}
	if l.Target != "https://example.com" {
		t.Fatalf("link payload = %+v", l)
	}
}

func TestChangePasswordNoStagingLeft(t *testing.T) {
	ws := newWS(t, true)
	note, _ := ws.CreateNote("", "甲")
	_ = ws.WriteNote(note, "正文\n")
	if err := ws.ChangePassword("pw123456", "new123456"); err != nil {
		t.Fatal(err)
	}
	var staged []string
	_ = filepath.WalkDir(ws.Root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".rekey") {
			staged = append(staged, p)
		}
		return nil
	})
	if len(staged) != 0 {
		t.Fatalf("temporary files left behind: %v", staged)
	}
}

func TestWikiLinkPathsAndMissing(t *testing.T) {
	ws := newWS(t, false)
	a, _ := ws.CreateFolder("", "甲")
	b, _ := ws.CreateFolder("", "乙")
	na, err := ws.CreateNote(a, "记录")
	if err != nil {
		t.Fatal(err)
	}
	nb, err := ws.CreateNote(b, "记录")
	if err != nil {
		t.Fatal(err)
	}
	src, err := ws.CreateNote(a, "来源")
	if err != nil {
		t.Fatal(err)
	}
	body := "同名 " + "[[" + "记录" + "]]" +
		"\n跨目录 " + "[[" + "乙/记录" + "]]" +
		"\n缺失 " + "[[" + "不存在" + "]]"
	if err := ws.WriteNote(src, body); err != nil {
		t.Fatal(err)
	}
	if err := ws.Reload(); err != nil {
		t.Fatal(err)
	}
	out := ws.Outgoing(src)
	if len(out) != 3 {
		t.Fatalf("outgoing = %d", len(out))
	}
	// the index keeps links per line in no particular order
	got := map[string]string{}
	for _, t := range out {
		got[t.Title] = t.Rel
	}
	if got["记录"] != na {
		t.Fatalf("bare name resolved to %q, want %q", got["记录"], na)
	}
	if got["乙/记录"] != nb {
		t.Fatalf("path form resolved to %q, want %q", got["乙/记录"], nb)
	}
	if got["不存在"] != "" {
		t.Fatalf("missing target resolved to %q", got["不存在"])
	}
	if got := ws.ResolveLink(src, "乙/记录"); got != nb {
		t.Fatalf("ResolveLink = %q", got)
	}
}
