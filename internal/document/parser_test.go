package document

import "testing"

func TestParseMarkdownSupportsLevelOneHeadings(t *testing.T) {
	t.Parallel()

	result := ParseMarkdown("# 主标题\n第一段内容\n## 二级标题\n第二段内容\n### 三级标题\n第三段内容")

	if result.Title != "主标题" {
		t.Fatalf("result.Title = %q", result.Title)
	}
	if len(result.Sections) != 3 {
		t.Fatalf("len(result.Sections) = %d, want 3", len(result.Sections))
	}
	if result.Sections[0].Title != "主标题" || result.Sections[0].Level != 1 {
		t.Fatalf("sections[0] = %+v", result.Sections[0])
	}
	if result.Sections[0].Order != 0 {
		t.Fatalf("sections[0].Order = %d, want 0", result.Sections[0].Order)
	}
	if result.Sections[1].Title != "二级标题" || result.Sections[1].Level != 2 {
		t.Fatalf("sections[1] = %+v", result.Sections[1])
	}
	if result.Sections[2].Title != "三级标题" || result.Sections[2].Level != 3 {
		t.Fatalf("sections[2] = %+v", result.Sections[2])
	}
}

func TestParseTextUsesFirstNonEmptyLineAsTitle(t *testing.T) {
	t.Parallel()

	result := ParseText("\n\n第一行标题\n第二行内容")
	if result.Title != "第一行标题" {
		t.Fatalf("result.Title = %q", result.Title)
	}
	if len(result.Sections) != 1 {
		t.Fatalf("len(result.Sections) = %d, want 1", len(result.Sections))
	}
}
