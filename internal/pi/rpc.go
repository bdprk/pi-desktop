package pi

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"syscall"
)

// Client manages one `pi --mode rpc` child process over NDJSON stdio.
type Client struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	mu     sync.Mutex
	events chan RPCEvent
	done   chan struct{}
}

// ResolveExecutable locates the pi CLI executable on Windows/PATH.
func ResolveExecutable() (string, error) {
	for _, name := range []string{"pi.cmd", "pi.exe", "pi"} {
		if p, err := exec.LookPath(name); err == nil {
			return p, nil
		}
	}
	return "", errors.New("pi CLI not found in PATH")
}

// Start launches a headless `pi --mode rpc` process without flashing a console window on Windows.
func Start(ctx context.Context, opts LaunchOptions) (*Client, error) {
	exe, err := ResolveExecutable()
	if err != nil {
		return nil, err
	}

	args := []string{"--mode", "rpc"}
	if opts.SessionPath != "" {
		args = append(args, "--session", opts.SessionPath)
	}
	if opts.Model != "" {
		args = append(args, "--model", opts.Model)
	}
	if opts.Thinking != "" {
		level := strings.ToLower(strings.TrimSpace(opts.Thinking))
		switch level {
		case "ultra", "max":
			level = "xhigh"
		}
		switch level {
		case "off", "minimal", "low", "medium", "high", "xhigh":
			args = append(args, "--thinking", level)
		}
	}
	switch opts.ToolPreset {
	case "none":
		args = append(args, "--no-builtin-tools")
	case "full":
		args = append(args, "--tools", "read,bash,edit,write,grep,find,ls")
	}
	if opts.Codemode {
		args = append(args, "--tools", "+codemode")
	}
	for _, sk := range opts.Skills {
		if strings.TrimSpace(sk) != "" {
			args = append(args, "--skill", sk)
		}
	}

	cmd := exec.CommandContext(ctx, exe, args...)
	if opts.Cwd != "" {
		cmd.Dir = opts.Cwd
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("pi stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("pi stdout pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start pi rpc: %w", err)
	}

	c := &Client{
		cmd:    cmd,
		stdin:  stdin,
		events: make(chan RPCEvent, 256),
		done:   make(chan struct{}),
	}
	go c.readLoop(stdout)
	return c, nil
}

func (c *Client) readLoop(r io.Reader) {
	defer close(c.done)
	defer close(c.events)
	br := bufio.NewReaderSize(r, 64*1024)
	for {
		// Strict LF-only framing per pi docs/rpc.md (do not split on U+2028/U+2029).
		rawLine, err := br.ReadBytes('\n')
		line := strings.TrimSpace(strings.TrimSuffix(string(rawLine), "\r\n"))
		if line != "" {
			var raw map[string]any
			if json.Unmarshal([]byte(line), &raw) == nil {
				c.events <- parseRPCEvent(raw)
			}
		}
		if err != nil {
			return
		}
	}
}

func parseRPCEvent(raw map[string]any) RPCEvent {
	ev := RPCEvent{Raw: raw}
	if t, ok := raw["type"].(string); ok {
		ev.Type = t
	}
	if cmd, ok := raw["command"].(string); ok {
		ev.Command = cmd
	}
	if okVal, ok := raw["success"].(bool); ok {
		ev.Success = okVal
	}
	if errStr, ok := raw["error"].(string); ok {
		ev.ErrorText = errStr
	}
	if data, ok := raw["data"].(map[string]any); ok {
		if disp, ok := data["disposition"].(string); ok {
			ev.Disposition = disp
		}
	}
	if d, ok := raw["delta"].(string); ok {
		ev.TextDelta = d
	}
	if th, ok := raw["thinking"].(string); ok {
		ev.Thinking = th
	}
	if tn, ok := raw["toolName"].(string); ok {
		ev.ToolName = tn
	}
	if ev.Type == "extension_ui_request" {
		req := &UIRequest{}
		if id, ok := raw["id"].(string); ok {
			req.ID = id
		}
		if kind, ok := raw["method"].(string); ok {
			req.Kind = kind
		}
		if title, ok := raw["title"].(string); ok {
			req.Title = title
		}
		if msg, ok := raw["message"].(string); ok {
			req.Message = msg
		}
		ev.UIRequest = req
	}
	return ev
}

// Events returns the read-only stream of RPC events.
func (c *Client) Events() <-chan RPCEvent { return c.events }

// SendCommand writes one NDJSON command frame to pi stdin.
func (c *Client) SendCommand(payload any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	_, err = c.stdin.Write(b)
	return err
}

// Prompt sends a user prompt to the active pi RPC session.
func (c *Client) Prompt(text string) error {
	return c.SendCommand(map[string]any{"type": "prompt", "message": text})
}

// Steer interrupts/steers the currently running agent turn.
func (c *Client) Steer(text string) error {
	return c.SendCommand(map[string]any{"type": "steer", "message": text})
}

// Abort cancels the active generation turn.
func (c *Client) Abort() error {
	return c.SendCommand(map[string]any{"type": "abort"})
}

// Compact triggers context compaction in the active session.
func (c *Client) Compact() error {
	return c.SendCommand(map[string]any{"type": "compact"})
}

// Fork branches the active session from a specific historical entry ID.
func (c *Client) Fork(entryID string) error {
	return c.SendCommand(map[string]any{"type": "fork", "entryId": entryID})
}

// ReplyUI sends the user's answer back for an Extension UI Bridge request.
func (c *Client) ReplyUI(resp UIResponse) error {
	resp.Type = "extension_ui_response"
	return c.SendCommand(resp)
}

// Close terminates the child process cleanly.
func (c *Client) Close() error {
	c.mu.Lock()
	_ = c.stdin.Close()
	c.mu.Unlock()
	if c.cmd.Process != nil {
		_ = c.cmd.Process.Kill()
	}
	<-c.done
	return nil
}
