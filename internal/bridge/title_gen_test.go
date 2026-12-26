package bridge

import (
	"strings"
	"testing"

	"github.com/bdprk/pi-desktop/internal/config"
)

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

func TestTitleGenerationArgsUseDedicatedSystemPrompt(t *testing.T) {
	args := titleGenerationArgs("deepseek/deepseek-flash", "请为以下对话生成一个标题", titleSystemPrompt)
	joined := strings.Join(args, "\n")
	if !strings.Contains(joined, "--system-prompt\n"+titleSystemPrompt) {
		t.Fatalf("title generation args missing dedicated system prompt: %v", args)
	}
	if !strings.Contains(joined, "--model\ndeepseek/deepseek-flash") {
		t.Fatalf("title generation args missing model: %v", args)
	}
}

func TestBuildTitlePromptKeepsConversationSeparate(t *testing.T) {
	prompt := buildTitlePrompt("帮我修一下启动黑窗", "已经修好了", false)
	for _, want := range []string{"用户说：帮我修一下启动黑窗", "助手回答：已经修好了"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("buildTitlePrompt missing %q: %s", want, prompt)
		}
	}
	if strings.Contains(prompt, "标题生成器") {
		t.Fatalf("buildTitlePrompt should leave system instructions out of the user prompt: %s", prompt)
	}
	if strings.ContainsAny(prompt, "\r\n") {
		t.Fatalf("buildTitlePrompt must be a single line so the CLI does not split it: %q", prompt)
	}
	if got := buildTitlePrompt("第一行\n第二行", "", false); strings.ContainsAny(got, "\r\n") {
		t.Fatalf("buildTitlePrompt should collapse user newlines: %q", got)
	}
}

func TestOrderTitleModelsPrefersFastModels(t *testing.T) {
	models := []config.ModelInfo{
		{Provider: "magpie", ID: "dots/dots3-note-prev"},
		{Provider: "magpie", ID: "deepseek/deepseek-flash", Reasoning: true},
		{Provider: "magpie", ID: "group/free", Reasoning: true},
	}
	ordered := orderTitleModels(models, "", "")
	if len(ordered) != 3 {
		t.Fatalf("orderTitleModels returned %d models, want 3", len(ordered))
	}
	if ordered[0].ID != "deepseek/deepseek-flash" && ordered[0].ID != "group/free" {
		t.Fatalf("orderTitleModels first = %q, want a fast model", ordered[0].ID)
	}
	if ordered[len(ordered)-1].ID != "dots/dots3-note-prev" {
		t.Fatalf("orderTitleModels last = %q, want dots model last", ordered[len(ordered)-1].ID)
	}
}

func TestCleanGeneratedTitleUsesFirstNonEmptyLine(t *testing.T) {
	got := cleanGeneratedTitle("标题：Python九九乘法表\n助手回答：这是解释")
	if got != "Python九九乘法表" {
		t.Fatalf("cleanGeneratedTitle = %q, want first non-empty line", got)
	}
}

func TestTitleGenerationEnglishVariant(t *testing.T) {
	args := titleGenerationArgs("openai/gpt-5.4", "fix the startup crash", titleSystemPromptEN)
	joined := strings.Join(args, "\n")
	if !strings.Contains(joined, "--system-prompt\n"+titleSystemPromptEN) {
		t.Fatalf("english args missing dedicated system prompt: %v", args)
	}
	prompt := buildTitlePrompt("fix the startup crash", "done", true)
	for _, want := range []string{"User: fix the startup crash", "Assistant: done"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("english buildTitlePrompt missing %q: %s", want, prompt)
		}
	}
	if strings.Contains(prompt, "用户说") || strings.Contains(prompt, "助手回答") {
		t.Fatalf("english buildTitlePrompt kept Chinese labels: %s", prompt)
	}
}
