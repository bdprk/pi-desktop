package pi

// RPCEvent represents a normalized streaming event emitted by `pi --mode rpc`.
type RPCEvent struct {
	Type        string         `json:"type"`
	Command     string         `json:"command,omitempty"`
	Disposition string         `json:"disposition,omitempty"`
	Success     bool           `json:"success,omitempty"`
	ErrorText   string         `json:"error,omitempty"`
	TextDelta   string         `json:"text_delta,omitempty"`
	Thinking   string         `json:"thinking,omitempty"`
	ToolName   string         `json:"tool_name,omitempty"`
	ToolInput  string         `json:"tool_input,omitempty"`
	ToolOutput string         `json:"tool_output,omitempty"`
	ToolOK     bool           `json:"tool_ok,omitempty"`
	InputTok   int64          `json:"input_tokens,omitempty"`
	OutputTok  int64          `json:"output_tokens,omitempty"`
	CacheTok   int64          `json:"cache_tokens,omitempty"`
	UIRequest  *UIRequest     `json:"ui_request,omitempty"`
	Raw        map[string]any `json:"-"`
}

// UIRequest represents an Extension UI Bridge prompt from pi (confirm/select/input/editor/notify).
type UIRequest struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"` // confirm | select | input | editor | notify
	Title   string   `json:"title"`
	Message string   `json:"message"`
	Options []string `json:"options,omitempty"`
}

// UIResponse is sent back to pi over stdin for an Extension UI Bridge request.
type UIResponse struct {
	Type     string `json:"type"`
	ID       string `json:"id"`
	Approved bool   `json:"approved,omitempty"`
	Value    string `json:"value,omitempty"`
}

// LaunchOptions configures a single `pi --mode rpc` session subprocess.
type LaunchOptions struct {
	Cwd            string
	SessionPath    string
	Model          string
	Thinking       string
	ToolPreset     string // none | default | full
	Codemode       bool
	Skills         []string
	ApprovalExtDir string
}
