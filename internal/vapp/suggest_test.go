package vapp

import "testing"

func TestPendingWikiQuery(t *testing.T) {
	cases := []struct {
		src    string
		wantOK bool
		start  int
		query  string
	}{
		{"见 [[", true, 4, ""},
		{"见 [[会议", true, 4, "会议"},
		{"见 [[会议]]", false, 0, ""},
		{"没有链接", false, 0, ""},
		{"a [[b]] c [[d", true, 10, "d"},
		{"multi\nline [[x", true, 11, "x"},
		{"见 【【会议", true, 4, "会议"}, // a Chinese input method's brackets
	}
	for _, c := range cases {
		start, q, ok := pendingWikiQuery(c.src)
		if ok != c.wantOK {
			t.Fatalf("pendingWikiQuery(%q) ok = %v, want %v", c.src, ok, c.wantOK)
		}
		if ok && (start != c.start || q != c.query) {
			t.Fatalf("pendingWikiQuery(%q) = (%d,%q), want (%d,%q)", c.src, start, q, c.start, c.query)
		}
	}
}

func TestPendingWikiQueryTooLong(t *testing.T) {
	long := "[[这是一段根本不可能成为笔记标题的超长内容因为它已经超过二十四个字符了"
	if _, _, ok := pendingWikiQuery(long); ok {
		t.Fatal("a fragment longer than a title should not offer suggestions")
	}
}

func TestWikiToMarkdown(t *testing.T) {
	got := wikiToMarkdown("见 [[会议纪要]] 与 【【读书笔记】】")
	want := "见 会议纪要 与 读书笔记"
	if got != want {
		t.Fatalf("wikiToMarkdown = %q, want %q", got, want)
	}
	if got := wikiToMarkdown("别名 [[真实标题|显示名]]"); got != "别名 显示名" {
		t.Fatalf("alias form = %q", got)
	}
	if got := wikiToMarkdown("```\n[[不动]]\n```"); got != "```\n[[不动]]\n```" {
		t.Fatalf("code fence was rewritten: %q", got)
	}
}

func TestTaskListGlyphs(t *testing.T) {
	got := wikiToMarkdown("- [ ] 未做\n- [x] 已做\n  * [X] 嵌套")
	want := "- ☐ 未做\n- ☑ 已做\n  * ☑ 嵌套"
	if got != want {
		t.Fatalf("task list = %q, want %q", got, want)
	}
	// inside a code fence the text stays untouched
	src := "```\n- [x] 代码里的不算\n```"
	if got := wikiToMarkdown(src); got != src {
		t.Fatalf("fence rewritten: %q", got)
	}
}
