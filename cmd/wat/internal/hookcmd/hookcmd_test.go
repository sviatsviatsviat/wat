package hookcmd

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	claudeidle "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/agent/teammateidle"
	claudestart "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/session/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/module"
	portablestart "github.com/sviatsviatsviat/wat/internal/portable/sessionstart"
)

const sessionStartPayload = `{"session_id":"s","hook_event_name":"SessionStart","source":"startup"}`

// enableHooks is the config file that enables the hooks named name.
func enableHooks(names ...string) string {
	var b strings.Builder
	for _, name := range names {
		b.WriteString("[hooks." + name + "]\nenabled = true\n")
	}
	return b.String()
}

// portableContext adds text as session context through a portable hook named
// "ctx".
func portableContext(name, text string) module.Module {
	return module.Module{Name: name, Hooks: []module.Hook{
		portablestart.Hook{Name: "ctx", Run: func(context.Context, module.Env, portablestart.Event) (*portablestart.Result, error) {
			return portablestart.Context(text), nil
		}},
	}}
}

// nativeContext adds text as session context through a Claude hook named
// "ctx".
func nativeContext(name, text string) module.Module {
	return module.Module{Name: name, Hooks: []module.Hook{
		claudestart.Hook{Name: "ctx", Run: func(context.Context, module.Env, claudestart.Event) (claudestart.Output, error) {
			return claudestart.Context(text), nil
		}},
	}}
}

// idleBlocker blocks an idle teammate through a Claude hook named "ctx".
func idleBlocker(name string) module.Module {
	return module.Module{Name: name, Hooks: []module.Hook{
		claudeidle.Hook{Name: "ctx", Run: func(context.Context, module.Env, claudeidle.Event) (claudeidle.Output, error) {
			return claudeidle.Block("keep working"), nil
		}},
	}}
}

// newProject creates a repository whose .wat/ holds the module files, a map
// from module name to the content of its config file.
func newProject(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".wat"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, ".wat", name+".toml"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// hooksOn is the files map that enables hook "ctx" in each named module.
func hooksOn(modules ...string) map[string]string {
	files := make(map[string]string, len(modules))
	for _, m := range modules {
		files[m] = enableHooks("ctx")
	}
	return files
}

type result struct {
	code           int
	stdout, stderr string
}

func runHook(t *testing.T, dir string, cfg Config, stdin string, mods ...module.Module) result {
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

var sessionStart = Config{Agent: "claude", Event: "SessionStart"}

func TestRun_modulesRunInModuleOrder(t *testing.T) {
	dir := newProject(t, hooksOn("alpha", "beta"))

	got := runHook(t, dir, sessionStart, sessionStartPayload, portableContext("alpha", "one"), nativeContext("beta", "two"))
	if got.code != 0 || got.stderr != "" {
		t.Fatalf("exit = %d, stderr = %q", got.code, got.stderr)
	}
	if !strings.Contains(got.stdout, `one\n\ntwo`) {
		t.Fatalf("stdout = %q, want one before two", got.stdout)
	}

	got = runHook(t, dir, sessionStart, sessionStartPayload, nativeContext("beta", "two"), portableContext("alpha", "one"))
	if got.code != 0 || !strings.Contains(got.stdout, `two\n\none`) {
		t.Fatalf("swapped order: exit = %d, stdout = %q, want two before one", got.code, got.stdout)
	}
}

func TestRun_onlyEnabledModulesRun(t *testing.T) {
	dir := newProject(t, hooksOn("beta"))

	got := runHook(t, dir, sessionStart, sessionStartPayload, portableContext("alpha", "one"), nativeContext("beta", "two"))
	if got.code != 0 {
		t.Fatalf("exit = %d, stderr = %q", got.code, got.stderr)
	}
	if strings.Contains(got.stdout, "one") || !strings.Contains(got.stdout, "two") {
		t.Fatalf("stdout = %q, want only the enabled module's context", got.stdout)
	}
}

func TestRun_noEnabledHooks(t *testing.T) {
	dir := newProject(t, nil)

	got := runHook(t, dir, sessionStart, sessionStartPayload, portableContext("alpha", "one"))
	if got.code != 0 || got.stdout != "" {
		t.Fatalf("exit = %d, stdout = %q, want 0 and no response", got.code, got.stdout)
	}
	if !strings.Contains(got.stderr, `no handlers for "SessionStart"`) {
		t.Fatalf("stderr = %q, want the no-handlers warning", got.stderr)
	}
}

func TestRun_disabledHooksDoNotRun(t *testing.T) {
	for name, content := range map[string]string{
		"file without hook tables": "",
		"hook disabled":            "[hooks.ctx]\nenabled = false\n",
	} {
		t.Run(name, func(t *testing.T) {
			dir := newProject(t, map[string]string{"alpha": content})
			got := runHook(t, dir, sessionStart, sessionStartPayload, nativeContext("alpha", "one"))
			if got.code != 0 || got.stdout != "" {
				t.Fatalf("exit = %d, stdout = %q, want 0 and no response", got.code, got.stdout)
			}
			if !strings.Contains(got.stderr, `no handlers for "SessionStart"`) {
				t.Fatalf("stderr = %q, want the no-handlers warning", got.stderr)
			}
		})
	}
}

func TestRun_unknownHookInConfigFails(t *testing.T) {
	dir := newProject(t, map[string]string{"alpha": enableHooks("nosuch")})
	for failClosed, want := range map[bool]int{false: ExitError, true: 2} {
		got := runHook(t, dir, Config{Agent: "claude", Event: "SessionStart", FailClosed: failClosed}, sessionStartPayload, nativeContext("alpha", "one"))
		if got.code != want || got.stdout != "" || !strings.Contains(got.stderr, `module "alpha" has no hook "nosuch"`) {
			t.Fatalf("fail-closed %v: exit = %d, stdout = %q, stderr = %q", failClosed, got.code, got.stdout, got.stderr)
		}
	}
}

func TestRun_otherEventHasNoHandlers(t *testing.T) {
	dir := newProject(t, hooksOn("alpha"))

	got := runHook(t, dir, Config{Agent: "claude", Event: "Stop"}, `{"hook_event_name":"Stop"}`, portableContext("alpha", "one"))
	if got.code != 0 || got.stdout != "" {
		t.Fatalf("exit = %d, stdout = %q", got.code, got.stdout)
	}
	if !strings.Contains(got.stderr, `no handlers for "Stop"`) {
		t.Fatalf("stderr = %q, want the no-handlers warning", got.stderr)
	}
}

func TestRun_passesThroughHookExitCodes(t *testing.T) {
	dir := newProject(t, hooksOn("alpha"))

	t.Run("block", func(t *testing.T) {
		got := runHook(t, dir, Config{Agent: "claude", Event: "TeammateIdle"}, `{"hook_event_name":"TeammateIdle"}`, idleBlocker("alpha"))
		if got.code != 2 || !strings.Contains(got.stderr, "keep working") {
			t.Fatalf("exit = %d, stderr = %q, want the hook's block", got.code, got.stderr)
		}
	})

	t.Run("undecodable payload", func(t *testing.T) {
		got := runHook(t, dir, sessionStart, `not json`, nativeContext("alpha", "two"))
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
		{agent: "claude", event: "SessionStart", wantOpen: 1, wantClosed: 2},
		{agent: "cursor", event: "sessionStart", wantOpen: 1, wantClosed: 2},
		{agent: "copilot", event: "SessionStart", wantOpen: 1, wantClosed: 1},
	} {
		t.Run("fail-closed hook failure "+tt.agent, func(t *testing.T) {
			for _, failClosed := range []bool{false, true} {
				cfg := Config{Agent: tt.agent, Event: tt.event, FailClosed: failClosed}
				got := runHook(t, dir, cfg, `not json`, portableContext("alpha", "two"))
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
		cfg := Config{Agent: "claude", Event: "TeammateIdle", FailClosed: true}
		got := runHook(t, dir, cfg, `{"hook_event_name":"TeammateIdle"}`, idleBlocker("alpha"))
		if got.code != 2 || !strings.Contains(got.stderr, "keep working") {
			t.Fatalf("exit = %d, stderr = %q, want the hook's block", got.code, got.stderr)
		}
		cfg = sessionStart
		cfg.FailClosed = true
		got = runHook(t, dir, cfg, sessionStartPayload, nativeContext("alpha", "two"))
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
		{agent: "claude", event: "SessionStart", wantClosed: 2},
		{agent: "cursor", event: "sessionStart", wantClosed: 2},
		{agent: "copilot", event: "SessionStart", wantClosed: 1},
	}
	for _, tt := range tests {
		for _, a := range agents {
			for _, failClosed := range []bool{false, true} {
				name := tt.name + " " + a.agent
				want := ExitError
				if failClosed {
					name += " fail-closed"
					want = a.wantClosed
				}
				t.Run(name, func(t *testing.T) {
					cfg := Config{Agent: a.agent, Event: a.event, FailClosed: failClosed}
					got := runHook(t, tt.dir(t), cfg, sessionStartPayload, portableContext("alpha", "one"))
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
	code := Run(context.Background(), sessionStart, Deps{
		Project: project.Deps{
			Getenv: func(string) string { return "" },
			Getwd:  func() (string, error) { return "/repo", nil },
			Stat:   func(string) (os.FileInfo, error) { return dirInfo{}, nil },
		},
		Config: config.Deps{
			ReadDir:  func(string) ([]os.DirEntry, error) { return nil, errors.New("permission denied") },
			ReadFile: os.ReadFile,
		},
		Stdin:  strings.NewReader(sessionStartPayload),
		Stdout: &bytes.Buffer{},
		Stderr: &stderr,
	})
	if code != ExitError || !strings.Contains(stderr.String(), "permission denied") {
		t.Fatalf("exit = %d, stderr = %q", code, stderr.String())
	}
}

type dirInfo struct{ os.FileInfo }

func (dirInfo) IsDir() bool { return true }
