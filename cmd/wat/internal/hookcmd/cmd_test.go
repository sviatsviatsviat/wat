package hookcmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const (
	agentAlpha = "alpha"
	agentGamma = "gamma"
)

const stopEvent = "Stop"

const stopPayload = `{"session_id":"s"}`

func decodeJSON(raw []byte) (common.Event, error) {
	if !json.Valid(raw) {
		return nil, errors.New("not json")
	}
	return testEvent{raw: string(raw)}, nil
}

func stopModule(name, agent string, out common.Output) hooktest.Module {
	target := common.Target{Agent: agent, Event: stopEvent, Decode: decodeJSON}
	return hooktest.Module{Name: name, Off: true, Hooks: []common.Hook{
		fakeHook{targets: []common.Target{target}, run: returning(out)},
	}}
}

func answering(name, text string) hooktest.Module {
	return stopModule(name, agentAlpha, foldOutput{body: text})
}

func denier(name string) hooktest.Module {
	return stopModule(name, agentAlpha, hooktest.BlockOutput("keep out"))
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
	build := hooktest.Build(hooktest.Agents(), mods...)
	code := cfg.run(t, Deps{Root: dir, Hooks: hooktest.Load(t, dir, build).Hooks(),
		Stdin:  strings.NewReader(stdin),
		Stdout: &stdout,
		Stderr: &stderr,
	})
	return cmdResult{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

var alphaStop = invocation{Agent: agentAlpha, Event: stopEvent}

func TestRun_modulesRunInModuleOrder(t *testing.T) {
	dir := newProject(t, hooksOn("alpha", "beta"))

	got := runHook(t, dir, alphaStop, stopPayload, answering("alpha", "one"), answering("beta", "two"))
	if got.code != 0 || got.stdout != "two" {
		t.Fatalf("exit = %d, stdout = %q, want the later module's answer", got.code, got.stdout)
	}

	got = runHook(t, dir, alphaStop, stopPayload, answering("beta", "two"), answering("alpha", "one"))
	if got.code != 0 || got.stdout != "one" {
		t.Fatalf("swapped order: exit = %d, stdout = %q, want one", got.code, got.stdout)
	}
}

func TestRun_noEnabledHooks(t *testing.T) {
	got := runHook(t, newProject(t, ""), alphaStop, stopPayload, answering("alpha", "one"))
	if got.code != 0 || got.stdout != "" {
		t.Fatalf("exit = %d, stdout = %q, want 0 and no response", got.code, got.stdout)
	}
	if !strings.Contains(got.stderr, `no handlers for "Stop"`) {
		t.Fatalf("stderr = %q, want the no-handlers warning", got.stderr)
	}
}

func TestRun_otherEventHasNoHandlers(t *testing.T) {
	dir := newProject(t, hooksOn("alpha"))

	got := runHook(t, dir, invocation{Agent: agentAlpha, Event: "PreToolUse"}, stopPayload, answering("alpha", "one"))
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
		got := runHook(t, dir, alphaStop, stopPayload, denier("alpha"))
		if got.code != 2 || !strings.Contains(got.stdout, "keep out") {
			t.Fatalf("exit = %d, stdout = %q, want the hook's block", got.code, got.stdout)
		}
	})

	for _, tt := range []struct {
		agent      string
		wantClosed int
	}{
		{agent: agentAlpha, wantClosed: 2},
		{agent: agentGamma, wantClosed: 1},
	} {
		t.Run("undecodable payload "+tt.agent, func(t *testing.T) {
			for _, failClosed := range []bool{false, true} {
				cfg := invocation{Agent: tt.agent, Event: stopEvent, FailClosed: failClosed}
				got := runHook(t, dir, cfg, `not json`, stopModule("alpha", tt.agent, foldOutput{}))
				want := exitError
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
		cfg := alphaStop
		cfg.FailClosed = true
		got := runHook(t, dir, cfg, stopPayload, denier("alpha"))
		if got.code != 2 || !strings.Contains(got.stdout, "keep out") {
			t.Fatalf("exit = %d, stdout = %q, want the hook's block", got.code, got.stdout)
		}
		got = runHook(t, dir, cfg, stopPayload, answering("alpha", "two"))
		if got.code != 0 {
			t.Fatalf("exit = %d, want 0", got.code)
		}
	})
}

func TestRun_projectError(t *testing.T) {
	agents := []struct {
		agent      string
		wantClosed int
	}{
		{agent: agentAlpha, wantClosed: 2},
		{agent: agentGamma, wantClosed: 1},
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
				cfg := invocation{Agent: a.agent, Event: stopEvent, FailClosed: failClosed}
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
