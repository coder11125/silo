package sandbox

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Request struct {
	Language string `json:"language"`
	Code     string `json:"code"`
	Timeout  int    `json:"timeout"` // seconds
}

type Result struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exit_code"`
	Error    string `json:"error,omitempty"`
	Duration int64  `json:"duration_ms"`
}

var maxOutputSize = 100 * 1024 // 100KB

var languageConfigs = map[string]struct {
	Command string
	Args    []string
	Ext     string
}{
	"python": {"python3", []string{"-c"}, ".py"},
	"python3": {"python3", []string{"-c"}, ".py"},
	"bash":   {"bash", []string{"-c"}, ".sh"},
	"shell":  {"bash", []string{"-c"}, ".sh"},
	"sh":     {"bash", []string{"-c"}, ".sh"},
	"node":   {"node", []string{"-e"}, ".js"},
	"js":     {"node", []string{"-e"}, ".js"},
	"javascript": {"node", []string{"-e"}, ".js"},
	"go":     {"go", []string{"run"}, ".go"},
	"golang": {"go", []string{"run"}, ".go"},
	"typescript": {"npx", []string{"tsx", "-e"}, ".ts"},
	"ts":     {"npx", []string{"tsx", "-e"}, ".ts"},
}

func Execute(req Request) Result {
	start := time.Now()

	cfg, ok := languageConfigs[req.Language]
	if !ok {
		return Result{Error: fmt.Sprintf("unsupported language: %s", req.Language)}
	}

	timeout := req.Timeout
	if timeout <= 0 || timeout > 60 {
		timeout = 30
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	var cmd *exec.Cmd

	if req.Language == "go" || req.Language == "golang" {
		tmpDir, err := os.MkdirTemp("", "silo-sandbox-*")
		if err != nil {
			return Result{Error: fmt.Sprintf("failed to create temp dir: %v", err)}
		}
		defer os.RemoveAll(tmpDir)

		mainFile := filepath.Join(tmpDir, "main.go")
		if err := os.WriteFile(mainFile, []byte(req.Code), 0644); err != nil {
			return Result{Error: fmt.Sprintf("failed to write temp file: %v", err)}
		}
		cmd = exec.CommandContext(ctx, cfg.Command, cfg.Args...)
		cmd.Dir = tmpDir
	} else {
		cmd = exec.CommandContext(ctx, cfg.Command, append(cfg.Args, req.Code)...)
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	duration := time.Since(start).Milliseconds()
	exitCode := 0

	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return Result{
				Error:    fmt.Sprintf("execution timed out after %ds", timeout),
				Duration: duration,
			}
		}
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			return Result{
				Error:    fmt.Sprintf("execution failed: %v", err),
				Duration: duration,
			}
		}
	}

	out := stdout.String()
	if len(out) > maxOutputSize {
		out = out[:maxOutputSize] + "\n... (output truncated)"
	}
	errOut := stderr.String()
	if len(errOut) > maxOutputSize {
		errOut = errOut[:maxOutputSize] + "\n... (output truncated)"
	}

	return Result{
		Stdout:   out,
		Stderr:   errOut,
		ExitCode: exitCode,
		Duration: duration,
	}
}

func SupportedLanguages() []string {
	var langs []string
	for k := range languageConfigs {
		if !strings.Contains(k, "/") {
			langs = append(langs, k)
		}
	}
	return langs
}
