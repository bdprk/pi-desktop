package bridge

import "testing"

func TestLooksLikeTitleInstruction(t *testing.T) {
	tests := []struct {
		title string
		want  bool
	}{
		{title: "生成简洁对话摘要标题", want: true},
		{title: "请用6到16个字生成标题", want: true},
		{title: "直接输出标题本身", want: true},
		{title: "九九乘法表代码", want: false},
		{title: "修复 Pi Desktop 启动问题", want: false},
		{title: "", want: false},
	}
	for _, test := range tests {
		if got := looksLikeTitleInstruction(test.title); got != test.want {
			t.Errorf("looksLikeTitleInstruction(%q) = %v, want %v", test.title, got, test.want)
		}
	}
}

func TestFallbackSummaryTitlePrefersConciseUserRequest(t *testing.T) {
	got := fallbackSummaryTitle("只回复OK两个字", "OK")
	if got != "只回复OK两个字" {
		t.Fatalf("fallbackSummaryTitle = %q, want user request", got)
	}
}
