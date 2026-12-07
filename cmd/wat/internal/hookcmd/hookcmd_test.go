package hookcmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	claudeportable "github.com/sviatsviatsviat/wat/internal/hookapis/claude/portable"
	copilotportable "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/portable"
	cursorportable "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/portable"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	claudestop "github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/stop/stopevent"
	cursorpre "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/pretooluse"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

const (
	agentClaude = "claude"
	agentCursor = "cursor"
)

const (
	stopEvent = "Stop"
)

const stopPayload = `{"session_id":"s","hook_event_name":"Stop"}`

// portableFollowUp asks the agent to follow up with text through a portable
// hook in the module "alpha".
func portableFollowUp(text string) modules.Module {
	run := func(context.Context, common.Env, portablestop.Event) (*portablestop.Result, error) {
		return portablestop.FollowUp(text), nil
	}
	return modules.Resolve([]modules.Module{{Name: "alpha", Hooks: []common.Hook{portablestop.Hook{Run: run}}}},
		claudeportable.Manifest(), copilotportable.Manifest(), cursorportable.Manifest())[0]
}

// nativeFollowUp asks Claude Code to follow up with text through a native hook.
func nativeFollowUp(name, text string) modules.Module {
	return modules.Module{Name: name, Hooks: []common.Hook{
		common.ResultHook[claudestop.Event, claudestop.Output]{Run: func(context.Context, common.Env, claudestop.Event) (claudestop.Output, error) {
			return claudestop.FollowUp(text), nil
		}},
	}}
}

// shellDenier blocks a shell command through a Cursor hook, which exits 2.
func shellDenier(name string) modules.Module {
	return modules.Module{Name: name, Hooks: []common.Hook{
		common.ResultHook[cursorpre.Event, common.Output]{Run: func(context.Context, common.Env, cursorpre.Event) (common.Output, error) {
			return hooktest.BlockOutput("keep out"), nil
		}},
	}}
}

// newProject creates a repository whose .wat/ holds the module files, a map
// from module name to the content of its config file.
func newProject(t *testing.T, files map[string]string) string {
	t.Helper()
	configs := make(map[string]string, len(files))
	for name, content := range files {
		configs[name+".toml"] = content
	}
	return hooktest.Project(t, configs)
}

// hooksOn is the files map that enables each named module.
func hooksOn(modules ...string) map[string]string {
	files := make(map[string]string, len(modules))
	for _, m := range modules {
		files[m] = ""
	}
	return files
}

type result struct {
	code           int
	stdout, stderr string
}

func runHook(t *testing.T, dir string, cfg Config, stdin string, mods ...modules.Module) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), cfg, Deps{
		Project: project.Deps{
			Getenv: func(string) string { return "" },
			Getwd:  func() (string, error) { return dir, nil },
			Stat:   os.Stat,
		},
		Config:  config.DefaultDeps(),
		Modules: mods,
		Stdin:   strings.NewReader(stdin),
		Stdout:  &stdout,
		Stderr:  &stderr,
	})
	return result{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

const shellPayload = `{"hook_event_name":"preToolUse","tool_name":"Shell","tool_input":{"command":"ls"}}`

var shellCommand = Config{Agent: agentCursor, Event: "preToolUse"}

var claudeStop = Config{Agent: agentClaude, Event: stopEvent}

func TestRun_modulesRunInModuleOrder(t *testing.T) {
	dir := newProject(t, hooksOn("alpha", "beta"))

	got := runHook(t, dir, claudeStop, stopPayload, portableFollowUp("one"), nativeFollowUp("beta", "two"))
	if got.code != 0 || got.stderr != "" {
		t.Fatalf("exit = %d, stderr = %q", got.code, got.stderr)
	}
	if !strings.Contains(got.stdout, `one\n\ntwo`) {
		t.Fatalf("stdout = %q, want one before two", got.stdout)
	}

	got = runHook(t, dir, claudeStop, stopPayload, nativeFollowUp("beta", "two"), portableFollowUp("one"))
	if got.code != 0 || !strings.Contains(got.stdout, `two\n\none`) {
		t.Fatalf("swapped order: exit = %d, stdout = %q, want two before one", got.code, got.stdout)
	}
}

func TestRun_onlyEnabledModulesRun(t *testing.T) {
	dir := newProject(t, hooksOn("beta"))

	got := runHook(t, dir, claudeStop, stopPayload, portableFollowUp("one"), nativeFollowUp("beta", "two"))
	if got.code != 0 {
		t.Fatalf("exit = %d, stderr = %q", got.code, got.stderr)
	}
	if strings.Contains(got.stdout, "one") || !strings.Contains(got.stdout, "two") {
		t.Fatalf("stdout = %q, want only the enabled module's follow-up", got.stdout)
	}
}

func TestRun_noEnabledHooks(t *testing.T) {
	for _, tt := range []struct {
		name string
		mod  modules.Module
	}{
		{"portable hook without config", portableFollowUp("one")},
		{"native hook without config", nativeFollowUp("alpha", "one")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := runHook(t, newProject(t, nil), claudeStop, stopPayload, tt.mod)
			if got.code != 0 || got.stdout != "" {
				t.Fatalf("exit = %d, stdout = %q, want 0 and no response", got.code, got.stdout)
			}
			if !strings.Contains(got.stderr, `no handlers for "Stop"`) {
				t.Fatalf("stderr = %q, want the no-handlers warning", got.stderr)
			}
		})
	}
}

func TestRun_hookTableInConfigFails(t *testing.T) {
	dir := newProject(t, map[string]string{"alpha": "[hooks.ctx]\nenabled = true\n"})
	for failClosed, want := range map[bool]int{false: ExitError, true: 2} {
		got := runHook(t, dir, Config{Agent: agentClaude, Event: stopEvent, FailClosed: failClosed}, stopPayload, nativeFollowUp("alpha", "one"))
		if got.code != want || got.stdout != "" || !strings.Contains(got.stderr, "unknown key hooks") {
			t.Fatalf("fail-closed %v: exit = %d, stdout = %q, stderr = %q", failClosed, got.code, got.stdout, got.stderr)
		}
	}
}

func TestRun_otherEventHasNoHandlers(t *testing.T) {
	dir := newProject(t, hooksOn("alpha"))

	got := runHook(t, dir, Config{Agent: agentClaude, Event: "PreToolUse"}, `{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"ls"}}`, portableFollowUp("one"))
	if got.code != 0 || got.stdout != "" {
		t.Fatalf("exit = %d, stdout = %q", got.code, got.stdout)
	}
	if !strings.Contains(got.stderr, `no handlers for "PreToolUse"`) {
		t.Fatalf("stderr = %q, want the no-handlers warning", got.stderr)
	}
}

func TestRun_passesThroughHookExitCodes(t *testing.T) {
	dir := newProject(t, hooksOn("alpha"))

	t.Run("block", func(t *testing.T) {
		got := runHook(t, dir, shellCommand, shellPayload, shellDenier("alpha"))
		if got.code != 2 || !strings.Contains(got.stdout, "keep out") {
			t.Fatalf("exit = %d, stdout = %q, want the hook's block", got.code, got.stdout)
		}
	})

	t.Run("undecodable payload", func(t *testing.T) {
		got := runHook(t, dir, claudeStop, `not json`, nativeFollowUp("alpha", "two"))
		if got.code != 1 || got.stderr == "" {
			t.Fatalf("exit = %d, stderr = %q, want a decode failure", got.code, got.stderr)
		}
	})

	// Claude Code and Cursor deny on exit 2 and let exit 1 through; Copilot
	// blocks on exit 1 and treats exit 2 as a warning.
	for _, tt := range []struct {
		agent, event string
		wantOpen     int
		wantClosed   int
	}{
		{agent: agentClaude, event: stopEvent, wantOpen: 1, wantClosed: 2},
		{agent: agentCursor, event: "stop", wantOpen: 1, wantClosed: 2},
		{agent: "copilot", event: stopEvent, wantOpen: 1, wantClosed: 1},
	} {
		t.Run("fail-closed hook failure "+tt.agent, func(t *testing.T) {
			for _, failClosed := range []bool{false, true} {
				cfg := Config{Agent: tt.agent, Event: tt.event, FailClosed: failClosed}
				got := runHook(t, dir, cfg, `not json`, portableFollowUp("two"))
				want := tt.wantOpen
				if failClosed {
					want = tt.wantClosed
				}
				if got.code != want || got.stderr == "" {
					t.Fatalf("fail-closed %v: exit = %d, stderr = %q, want %d and a diagnostic", failClosed, got.code, got.stderr, want)
				}
			}
		})
	}

	t.Run("fail-closed passes through successful codes", func(t *testing.T) {
		cfg := shellCommand
		cfg.FailClosed = true
		got := runHook(t, dir, cfg, shellPayload, shellDenier("alpha"))
		if got.code != 2 || !strings.Contains(got.stdout, "keep out") {
			t.Fatalf("exit = %d, stdout = %q, want the hook's block", got.code, got.stdout)
		}
		cfg = claudeStop
		cfg.FailClosed = true
		got = runHook(t, dir, cfg, stopPayload, nativeFollowUp("alpha", "two"))
		if got.code != 0 {
			t.Fatalf("exit = %d, want 0", got.code)
		}
	})
}

func TestRun_projectAndConfigErrors(t *testing.T) {
	tests := []struct {
		name       string
		dir        func(t *testing.T) string
		wantStderr string
	}{
		{
			name:       "no project",
			dir:        func(t *testing.T) string { return t.TempDir() },
			wantStderr: "no .wat/ directory found",
		},
		{
			name:       "unknown module file",
			dir:        func(t *testing.T) string { return newProject(t, map[string]string{"nosuch": ""}) },
			wantStderr: `no module named "nosuch"`,
		},
	}
	// The fail-closed code is the agent's: Copilot blocks on exit 1 and takes
	// exit 2 for a warning.
	agents := []struct {
		agent, event string
		wantClosed   int
	}{
		{agent: agentClaude, event: stopEvent, wantClosed: 2},
		{agent: agentCursor, event: "stop", wantClosed: 2},
		{agent: "copilot", event: stopEvent, wantClosed: 1},
	}
	for _, tt := range tests {
		for _, a := range agents {
			for _, failClosed := range []bool{false, true} {
				var name strings.Builder
				fmt.Fprintf(&name, "%s %s", tt.name, a.agent)
				want := ExitError
				if failClosed {
					name.WriteString(" fail-closed")
					want = a.wantClosed
				}
				t.Run(name.String(), func(t *testing.T) {
					cfg := Config{Agent: a.agent, Event: a.event, FailClosed: failClosed}
					got := runHook(t, tt.dir(t), cfg, stopPayload, portableFollowUp("one"))
					if got.code != want {
						t.Fatalf("exit = %d, want %d (stderr %q)", got.code, want, got.stderr)
					}
					if got.stdout != "" || !strings.Contains(got.stderr, "wat hook: ") || !strings.Contains(got.stderr, tt.wantStderr) {
						t.Fatalf("stdout = %q, stderr = %q, want a wat hook diagnostic containing %q", got.stdout, got.stderr, tt.wantStderr)
					}
				})
			}
		}
	}
}

func TestRun_unreadableConfigDirectory(t *testing.T) {
	var stderr bytes.Buffer
	code := Run(context.Background(), claudeStop, Deps{
		Project: project.Deps{
			Getenv: func(string) string { return "" },
			Getwd:  func() (string, error) { return "/repo", nil },
			Stat:   func(string) (os.FileInfo, error) { return dirInfo{}, nil },
		},
		Config: config.Deps{
			ReadDir:  func(string) ([]os.DirEntry, error) { return nil, errors.New("permission denied") },
			ReadFile: os.ReadFile,
		},
		Stdin:  strings.NewReader(stopPayload),
		Stdout: &bytes.Buffer{},
		Stderr: &stderr,
	})
	if code != ExitError || !strings.Contains(stderr.String(), "permission denied") {
		t.Fatalf("exit = %d, stderr = %q", code, stderr.String())
	}
}
