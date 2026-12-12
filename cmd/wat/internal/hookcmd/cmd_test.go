package hookcmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	claudeportable "github.com/sviatsviatsviat/wat/internal/hookapis/claude/portable"
	copilotportable "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/portable"
	cursorportable "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/portable"

	claudestop "github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/stop/stopevent"
	cursorpre "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/pretooluse"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

const (
	agentClaude  = "claude"
	agentCursor  = "cursor"
	agentCopilot = "copilot"
)

const (
	stopEvent = "Stop"
)

const stopPayload = `{"session_id":"s","hook_event_name":"Stop"}`

func portableFollowUp(text string) hooktest.Module {
	run := func(context.Context, common.Env, portablestop.Event) (*portablestop.Result, error) {
		return portablestop.FollowUp(text), nil
	}
	return hooktest.Module{Name: "alpha", Off: true, Hooks: []common.Hook{portablestop.Hook{Run: run}}}
}

func nativeFollowUp(name, text string) hooktest.Module {
	return hooktest.Module{Name: name, Off: true, Hooks: []common.Hook{
		common.ResultHook[claudestop.Event, *claudestop.Output]{Run: func(context.Context, common.Env, claudestop.Event) (*claudestop.Output, error) {
			return claudestop.FollowUp(text), nil
		}},
	}}
}

func shellDenier(name string) hooktest.Module {
	return hooktest.Module{Name: name, Off: true, Hooks: []common.Hook{
		common.ResultHook[cursorpre.Event, common.Output]{Run: func(context.Context, common.Env, cursorpre.Event) (common.Output, error) {
			return hooktest.BlockOutput("keep out"), nil
		}},
	}}
}

func newProject(t *testing.T, config string) string {
	t.Helper()
	return hooktest.Project(t, config)
}

func hooksOn(modules ...string) string {
	enabled := make([]string, len(modules))
	for i, m := range modules {
		enabled[i] = fmt.Sprintf("%q: {\"enabled\": true}", m)
	}
	return fmt.Sprintf("{%s}", strings.Join(enabled, ", "))
}

type cmdResult struct {
	code           int
	stdout, stderr string
}

func runHook(t *testing.T, dir string, cfg invocation, stdin string, mods ...hooktest.Module) cmdResult {
	t.Helper()
	var stdout, stderr bytes.Buffer
	build := hooktest.Build(hooktest.Agents(claudeportable.Register, copilotportable.Register, cursorportable.Register), mods...)
	code := cfg.run(t, Deps{Root: dir, Hooks: hooktest.Load(t, dir, build).Hooks(),
		Stdin:  strings.NewReader(stdin),
		Stdout: &stdout,
		Stderr: &stderr,
	})
	return cmdResult{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

const shellPayload = `{"hook_event_name":"preToolUse","tool_name":"Shell","tool_input":{"command":"ls"}}`

var shellCommand = invocation{Agent: agentCursor, Event: "preToolUse"}

var claudeStop = invocation{Agent: agentClaude, Event: stopEvent}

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

func TestRun_noEnabledHooks(t *testing.T) {
	for _, tt := range []struct {
		name string
		mod  hooktest.Module
	}{
		{"portable hook without config", portableFollowUp("one")},
		{"native hook without config", nativeFollowUp("alpha", "one")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := runHook(t, newProject(t, ""), claudeStop, stopPayload, tt.mod)
			if got.code != 0 || got.stdout != "" {
				t.Fatalf("exit = %d, stdout = %q, want 0 and no response", got.code, got.stdout)
			}
			if !strings.Contains(got.stderr, `no handlers for "Stop"`) {
				t.Fatalf("stderr = %q, want the no-handlers warning", got.stderr)
			}
		})
	}
}

func TestRun_otherEventHasNoHandlers(t *testing.T) {
	dir := newProject(t, hooksOn("alpha"))

	got := runHook(t, dir, invocation{Agent: agentClaude, Event: "PreToolUse"}, `{"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"ls"}}`, portableFollowUp("one"))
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
		{agent: agentCopilot, event: stopEvent, wantOpen: 1, wantClosed: 1},
	} {
		t.Run("fail-closed hook failure "+tt.agent, func(t *testing.T) {
			for _, failClosed := range []bool{false, true} {
				cfg := invocation{Agent: tt.agent, Event: tt.event, FailClosed: failClosed}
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

func TestRun_projectError(t *testing.T) {
	// The fail-closed code is the agent's: Copilot blocks on exit 1 and takes
	// exit 2 for a warning.
	agents := []struct {
		agent, event string
		wantClosed   int
	}{
		{agent: agentClaude, event: stopEvent, wantClosed: 2},
		{agent: agentCursor, event: "stop", wantClosed: 2},
		{agent: agentCopilot, event: stopEvent, wantClosed: 1},
	}
	for _, a := range agents {
		for _, failClosed := range []bool{false, true} {
			var name strings.Builder
			fmt.Fprintf(&name, "%s", a.agent)
			want := exitError
			if failClosed {
				name.WriteString(" fail-closed")
				want = a.wantClosed
			}
			t.Run(name.String(), func(t *testing.T) {
				var stdout, stderr bytes.Buffer
				cfg := invocation{Agent: a.agent, Event: a.event, FailClosed: failClosed}
				code := cfg.run(t, Deps{
					ProjectErr: errors.New("permission denied"),
					Stdin:      strings.NewReader(stopPayload),
					Stdout:     &stdout,
					Stderr:     &stderr,
				})
				if code != want {
					t.Fatalf("exit = %d, want %d (stderr %q)", code, want, stderr.String())
				}
				if stdout.Len() != 0 || !strings.Contains(stderr.String(), "wat hook: permission denied") {
					t.Fatalf("stdout = %q, stderr = %q, want a wat hook diagnostic", stdout.String(), stderr.String())
				}
			})
		}
	}
}

func TestFailClosedExit(t *testing.T) {
	tests := map[string]int{
		agentClaude:  2, // exit 1 is non-blocking
		agentCursor:  2, // exit 1 is fail-open
		agentCopilot: 1, // exit 2 is only a warning
		"nosuch":     1,
	}
	for agent, want := range tests {
		if got := failClosedExit(agent); got != want {
			t.Errorf("failClosedExit(%q) = %d, want %d", agent, got, want)
		}
	}
}
