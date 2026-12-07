package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	claudepre "github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor"
	cursorpre "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/pretooluse"
)

const (
	agentCursor      = "cursor"
	cursorShellEvent = "preToolUse"
	cursorShellInput = `{"hook_event_name":"preToolUse","tool_name":"Shell","tool_input":{"command":"ls"}}`
	claudeShellInput = `{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"ls"}}`
	denyReason       = "keep out"
)

const (
	flagEvent = "--event"
)

const (
	flagAgent      = "--agent"
	flagFailClosed = "--fail-closed"
	stopEvent      = "Stop"
)

// captureStreams replaces the command's stdout and stderr for the test.
func captureStreams(t *testing.T) (out, errOut *bytes.Buffer) {
	t.Helper()
	prevStdout, prevStderr := stdout, stderr
	out, errOut = &bytes.Buffer{}, &bytes.Buffer{}
	stdout, stderr = out, errOut
	t.Cleanup(func() { stdout, stderr = prevStdout, prevStderr })
	return out, errOut
}

// useHookDeps replaces watHookDepsFn with deps for the repository at root.
func useHookDeps(t *testing.T, root, stdin string, mods []modules.Module) {
	t.Helper()
	prev := watHookDepsFn
	watHookDepsFn = func() hookcmd.Deps {
		d := hookcmd.Deps{
			Project: project.DefaultDeps(),
			Config:  config.DefaultDeps(),
			Modules: mods,
			Stdin:   strings.NewReader(stdin),
			Stdout:  stdout,
			Stderr:  stderr,
		}
		d.Project.Getenv = func(key string) string {
			if key == project.ProjectDirEnv {
				return root
			}
			return ""
		}
		return d
	}
	t.Cleanup(func() { watHookDepsFn = prev })
}

// hookModule denies a shell command: on Cursor with exit code 2, on Claude
// Code with a response and exit code 0.
func hookModule() []modules.Module {
	return []modules.Module{{Name: demoModuleName, Hooks: []common.Hook{
		common.ResultHook[claudepre.Event, claudepre.Output]{Run: func(context.Context, common.Env, claudepre.Event) (claudepre.Output, error) {
			return claudepre.Deny(denyReason), nil
		}},
		common.ResultHook[cursorpre.Event, cursorpre.Output]{Run: func(context.Context, common.Env, cursorpre.Event) (cursorpre.Output, error) {
			return cursor.DenyPermission(denyReason), nil
		}},
	}}}
}

// The dispatch behavior is covered in the hookcmd package; these tests cover
// what the command layer adds: flag parsing, help and the exit-code mapping.
func TestRunHook_exitCodes(t *testing.T) {
	for _, tt := range runHookExitCodesCases {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{}
			if tt.enabled {
				files["demo.toml"] = ""
			}
			root := hooktest.Project(t, files)
			outBuf, errBuf := captureStreams(t)
			stdin := tt.stdin
			if stdin == "" {
				stdin = cursorShellInput
			}
			useHookDeps(t, root, stdin, hookModule())

			code := run(append([]string{"hook"}, tt.args...))

			if code != tt.wantCode {
				t.Fatalf("exit = %d, want %d\nstdout:\n%s\nstderr:\n%s", code, tt.wantCode, outBuf.String(), errBuf.String())
			}
			if tt.wantStdout == "" && outBuf.Len() != 0 {
				t.Errorf("stdout = %q, want empty", outBuf.String())
			}
			if !strings.Contains(outBuf.String(), tt.wantStdout) {
				t.Errorf("stdout = %q, want it to contain %q", outBuf.String(), tt.wantStdout)
			}
			if !strings.Contains(errBuf.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", errBuf.String(), tt.wantStderr)
			}
		})
	}
}

type runHookExitCodesCase struct {
	name       string
	enabled    bool
	args       []string
	stdin      string // payload; empty means the Cursor shell payload
	wantCode   int
	wantStderr string
	wantStdout string // empty means stdout must be empty
}

var runHookExitCodesCases = []runHookExitCodesCase{
	{
		name:       "hook block passes through",
		enabled:    true,
		args:       []string{flagAgent, agentCursor, flagEvent, cursorShellEvent},
		wantCode:   2,
		wantStdout: denyReason,
	},
	{
		name:     "disabled module does nothing",
		args:     []string{flagAgent, agentCursor, flagEvent, cursorShellEvent},
		wantCode: exitOK,
	},
	{
		name:     "event without hooks",
		enabled:  true,
		args:     []string{flagAgent, agentClaude, flagEvent, stopEvent},
		wantCode: exitOK,
	},
	{
		name:       "missing event",
		enabled:    true,
		args:       []string{flagAgent, agentClaude},
		wantCode:   exitUsage,
		wantStderr: "--agent and --event are required",
	},
	{
		name:       "missing agent",
		enabled:    true,
		args:       []string{flagEvent, stopEvent},
		wantCode:   exitUsage,
		wantStderr: "--agent and --event are required",
	},
	{
		name:       "unknown agent",
		enabled:    true,
		args:       []string{flagAgent, "nosuch", flagEvent, stopEvent},
		wantCode:   exitUsage,
		wantStderr: "unknown agent dialect",
	},
	{
		name:       "positional argument",
		args:       []string{flagAgent, agentClaude, flagEvent, stopEvent, "extra"},
		wantCode:   exitUsage,
		wantStderr: "unexpected positional arguments",
	},
	{
		name:       "unknown flag",
		args:       []string{"-x"},
		wantCode:   exitUsage,
		wantStderr: "wat hook:",
	},
	{
		name:       "hook failure fail-closed",
		enabled:    true,
		args:       []string{flagAgent, agentCursor, flagEvent, cursorShellEvent, flagFailClosed},
		stdin:      "not json",
		wantCode:   2,
		wantStderr: "decode",
	},
	{
		name:       "hook failure fail-open",
		enabled:    true,
		args:       []string{flagAgent, agentCursor, flagEvent, cursorShellEvent},
		stdin:      "not json",
		wantCode:   exitUsage,
		wantStderr: "decode",
	},
	{
		name:       "agent alias",
		enabled:    true,
		args:       []string{flagAgent, "claude-code", flagEvent, "PreToolUse"},
		stdin:      claudeShellInput,
		wantCode:   exitOK,
		wantStdout: denyReason,
	},
}

func TestRunHook_projectErrorsFailClosed(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
	}{
		{name: "open", args: []string{flagAgent, agentClaude, flagEvent, stopEvent}, wantCode: exitUsage},
		{name: "closed", args: []string{flagAgent, agentClaude, flagEvent, stopEvent, flagFailClosed}, wantCode: 2},
		{name: "closed cursor", args: []string{flagAgent, agentCursor, flagEvent, "stop", flagFailClosed}, wantCode: 2},
		// Copilot blocks on exit 1 and takes exit 2 for a warning.
		{name: "closed copilot", args: []string{flagAgent, "copilot", flagEvent, stopEvent, flagFailClosed}, wantCode: exitUsage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir() // no .wat/
			outBuf, errBuf := captureStreams(t)
			useHookDeps(t, root, `{}`, hookModule())

			code := run(append([]string{"hook"}, tt.args...))

			if code != tt.wantCode {
				t.Fatalf("exit = %d, want %d", code, tt.wantCode)
			}
			if outBuf.Len() != 0 || !strings.Contains(errBuf.String(), "wat hook:") {
				t.Fatalf("stdout = %q, stderr = %q", outBuf.String(), errBuf.String())
			}
		})
	}
}

func TestRunHook_help(t *testing.T) {
	assertCommandHelp(t, "hook", "wat hook", "-agent", "-event", "-fail-closed", "both are required")
}

func assertCommandHelp(t *testing.T, command string, expected ...string) {
	t.Helper()
	out, errOut := captureStreams(t)
	if code := run([]string{command, "-h"}); code != exitOK {
		t.Fatalf("exit = %d, want %d", code, exitOK)
	}
	for _, want := range expected {
		if !strings.Contains(out.String(), want) {
			t.Errorf("stdout missing %q:\n%s", want, out.String())
		}
	}
	if errOut.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", errOut.String())
	}
}
