package vapp

import "testing"

func TestHeadingOf(t *testing.T) {
	cases := []struct {
		line  string
		level int
		text  string
		ok    bool
	}{
		{"# 标题", 1, "标题", true},
		{"### 三级 ## 尾巴", 3, "三级 ## 尾巴", true},
		{"####### 七个井号", 0, "", false},
		{"#没有空格", 0, "", false},
		{"# ", 0, "", false},
		{"正文", 0, "", false},
	}
	for _, c := range cases {
		lvl, text, ok := headingOf(c.line)
		if ok != c.ok || lvl != c.level || text != c.text {
			t.Fatalf("headingOf(%q) = (%d,%q,%v), want (%d,%q,%v)",
				c.line, lvl, text, ok, c.level, c.text, c.ok)
		}
	}
}

func TestSplitBlocksKeepsHeadingsSeparate(t *testing.T) {
	blocks := splitBlocks("# 标题\n正文一\n\n## 小节\n正文二\n")
	if len(blocks) != 4 {
		t.Fatalf("blocks = %d: %+v", len(blocks), blocks)
	}
	want := []string{"# 标题", "正文一", "## 小节", "正文二"}
	for i, w := range want {
		if blocks[i].text != w {
			t.Fatalf("block %d = %q, want %q", i, blocks[i].text, w)
		}
	}
}
