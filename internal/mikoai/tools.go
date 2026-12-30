package mikoai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// ToolPolicy is set once at launch. Requests cannot grant themselves permissions.
type ToolPolicy struct {
	Web     *TinyFish
	Approve func(context.Context, string, string) bool
}

func defineTool(name, description, arg string) Tool {
	return Tool{
		Type: "function",
		Function: ToolFunction{
			Name:        name,
			Description: description,
			Parameters: map[string]any{
				"type":       "object",
				"properties": map[string]any{arg: map[string]string{"type": "string"}},
				"required":   []string{arg},
			},
		},
	}
}

func (p ToolPolicy) tools() []Tool {
	var tools []Tool
	if p.Web != nil {
		tools = append(tools,
			defineTool("web_search", "Search the web for current facts. Never include private data.", "query"),
			defineTool("web_fetch", "Read a public webpage by URL. Never send private URLs, credentials or tokens.", "url"),
		)
	}
	if p.Approve != nil {
		tools = append(tools,
			defineTool("read_file", "Read a text file by absolute path with user approval.", "path"),
			defineTool("run_command", "Run a shell command with user approval.", "command"),
		)
	}
	return tools
}

const maxToolCalls = 4

// A tool session lasts one user turn. Its permissions can only narrow.
type toolSession struct {
	policy    ToolPolicy
	remaining int
}

func (s *toolSession) apply(ctx context.Context, req *ollamaRequest, assistant Message) error {
	if len(assistant.ToolCalls) > s.remaining {
		return errors.New("tool call limit reached")
	}
	if len(req.Tools) == 0 {
		return errors.New("unexpected tool call")
	}
	req.Messages = append(req.Messages, assistant)
	for _, call := range assistant.ToolCalls {
		// Keep web results and local operations in separate turns.
		if call.Function.Name == "web_search" || call.Function.Name == "web_fetch" {
			s.policy.Approve = nil
		} else {
			s.policy.Web = nil
		}
		result, err := s.policy.execute(ctx, call.Function.Name, call.Function.Arguments)
		if err != nil {
			return fmt.Errorf("tool failed: %w", err)
		}
		s.remaining--
		req.Messages = append(req.Messages, Message{
			Role:       "tool",
			ToolName:   call.Function.Name,
			ToolCallID: call.ID,
			Content:    result,
		})
	}
	// With no budget left, ask for a plain summary of the collected results.
	req.Tools = nil
	if s.remaining > 0 {
		req.Tools = s.policy.tools()
	}
	return nil
}

type toolArgs struct {
	URL     string `json:"url"`
	Query   string `json:"query"`
	Path    string `json:"path"`
	Command string `json:"command"`
}

func (p ToolPolicy) execute(ctx context.Context, name string, args json.RawMessage) (string, error) {
	var a toolArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if p.Web != nil {
		switch name {
		case "web_search":
			return p.Web.search(ctx, a.Query)
		case "web_fetch":
			return p.Web.fetch(ctx, a.URL)
		}
	}
	if p.Approve == nil {
		return "", errors.New("tool disabled")
	}
	var value string
	switch name {
	case "read_file":
		value = a.Path
		if !filepath.IsAbs(value) {
			return "", errors.New("expected absolute path")
		}
	case "run_command":
		value = a.Command
	default:
		return "", errors.New("unknown tool")
	}
	if strings.TrimSpace(value) == "" || len(value) > 2048 {
		return "", errors.New("empty or oversized tool argument")
	}
	if ctx.Err() != nil || !p.Approve(ctx, name, value) {
		return "", errors.New("tool request declined")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if name == "read_file" {
		return ReadFileContent(value)
	}
	return runCommand(ctx, value)
}

const (
	cmdTimeout   = 30 * time.Second
	cmdMaxOutput = 50 * 1024
	maxFileSize  = 256 * 1024
)

type limitedOutput struct {
	buf       bytes.Buffer
	truncated bool
}

func (b *limitedOutput) Write(data []byte) (int, error) {
	n := len(data)
	if remaining := cmdMaxOutput - b.buf.Len(); n > remaining {
		data = data[:remaining]
		b.truncated = true
	}
	b.buf.Write(data)
	return n, nil
}

func runCommand(parent context.Context, command string) (string, error) {
	if strings.TrimSpace(command) == "" {
		return "", errors.New("command is empty")
	}
	ctx, cancel := context.WithTimeout(parent, cmdTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	var output limitedOutput
	cmd.Stdout, cmd.Stderr = &output, &output
	err := cmd.Run()
	out := output.buf.String()
	if output.truncated {
		out += "\n... (output truncated)"
	}
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	if err != nil {
		return out, fmt.Errorf("exit error: %w", err)
	}
	return out, nil
}

func ReadFileContent(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", errors.New("path is empty")
	}
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", fmt.Errorf("cannot access file: %w", err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("directory or special file")
	}
	if info.Size() > maxFileSize {
		return "", errors.New("file too large")
	}
	data, err := io.ReadAll(io.LimitReader(file, maxFileSize+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxFileSize {
		return "", errors.New("file too large")
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return "", errors.New("file appears to be binary")
	}
	return string(data), nil
}
