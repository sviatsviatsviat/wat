package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookcmd"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/teammateidle"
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

func hookModule() []modules.Module {
	return []modules.Module{{Name: "demo", Hooks: []common.Hook{
		teammateidle.Hook{Run: func(context.Context, common.Env, teammateidle.Event) (teammateidle.Output, error) {
			return claude.BlockExit(teammateidle.Target(), "keep working"), nil
		}},
	}}}
}

// The dispatch behavior is covered in the hookcmd package; these tests cover
// what the command layer adds: flag parsing, help and the exit-code mapping.
func TestRunHook_exitCodes(t *testing.T) {
	const payload = `{"hook_event_name":"TeammateIdle"}`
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
				stdin = payload
			}
			useHookDeps(t, root, stdin, hookModule())

			code := run(append([]string{"hook"}, tt.args...))

			if code != tt.wantCode {
				t.Fatalf("exit = %d, want %d\nstdout:\n%s\nstderr:\n%s", code, tt.wantCode, outBuf.String(), errBuf.String())
			}
			if outBuf.Len() != 0 {
				t.Errorf("stdout = %q, want empty", outBuf.String())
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
	stdin      string // payload; empty means the TeammateIdle payload
	wantCode   int
	wantStderr string
}

var runHookExitCodesCases = []runHookExitCodesCase{
	{
		name:       "hook block passes through",
		enabled:    true,
		args:       []string{"--agent", "claude", "--event", "TeammateIdle"},
		wantCode:   2,
		wantStderr: "keep working",
	},
	{
		name:     "disabled module does nothing",
		args:     []string{"--agent", "claude", "--event", "TeammateIdle"},
		wantCode: exitOK,
	},
	{
		name:     "event without hooks",
		enabled:  true,
		args:     []string{"--agent", "claude", "--event", "Stop"},
		wantCode: exitOK,
	},
	{
		name:       "missing event",
		enabled:    true,
		args:       []string{"--agent", "claude"},
		wantCode:   exitUsage,
		wantStderr: "--agent and --event are required",
	},
	{
		name:       "missing agent",
		enabled:    true,
		args:       []string{"--event", "Stop"},
		wantCode:   exitUsage,
		wantStderr: "--agent and --event are required",
	},
	{
		name:       "unknown agent",
		enabled:    true,
		args:       []string{"--agent", "nosuch", "--event", "Stop"},
		wantCode:   exitUsage,
		wantStderr: "unknown agent dialect",
	},
	{
		name:       "positional argument",
		args:       []string{"--agent", "claude", "--event", "Stop", "extra"},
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
		args:       []string{"--agent", "claude", "--event", "TeammateIdle", "--fail-closed"},
		stdin:      "not json",
		wantCode:   2,
		wantStderr: "decode",
	},
	{
		name:       "hook failure fail-open",
		enabled:    true,
		args:       []string{"--agent", "claude", "--event", "TeammateIdle"},
		stdin:      "not json",
		wantCode:   exitUsage,
		wantStderr: "decode",
	},
	{
		name:     "agent alias",
		enabled:  true,
		args:     []string{"--agent", "claude-code", "--event", "TeammateIdle"},
		wantCode: 2,
	},
}

func TestRunHook_projectErrorsFailClosed(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
	}{
		{name: "open", args: []string{"--agent", "claude", "--event", "Stop"}, wantCode: exitUsage},
		{name: "closed", args: []string{"--agent", "claude", "--event", "Stop", "--fail-closed"}, wantCode: 2},
		{name: "closed cursor", args: []string{"--agent", "cursor", "--event", "stop", "--fail-closed"}, wantCode: 2},
		// Copilot blocks on exit 1 and takes exit 2 for a warning.
		{name: "closed copilot", args: []string{"--agent", "copilot", "--event", "Stop", "--fail-closed"}, wantCode: exitUsage},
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
