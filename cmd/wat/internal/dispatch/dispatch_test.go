package dispatch

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/stop/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const (
	badName   = "bad"
	otherName = "other"
)

// decodes counts the calls of the decoder of the target made by target.
var decodeCalls atomic.Int32

func target(agent, event string) common.Target {
	return common.Target{Agent: agent, Event: event, Decode: func(raw []byte) (common.Event, error) {
		decodeCalls.Add(1)
		return testEvent{raw: string(raw)}, nil
	}}
}

func returning(out common.Output) func(context.Context, common.Env, common.Event) (common.Output, error) {
	return func(context.Context, common.Env, common.Event) (common.Output, error) { return out, nil }
}

func hook(name string, run func(context.Context, common.Env, common.Event) (common.Output, error)) fakeHook {
	return fakeHook{name: name, targets: []common.Target{target(fakeAgent, testEventName)}, run: run}
}

// cfg returns the Config whose hooks are those of each module, in order.
func cfg(mods ...[]common.Hook) *config.Config {
	var hooks []common.Hook
	for _, m := range mods {
		hooks = append(hooks, m...)
	}
	return &config.Config{Hooks: hooks}
}

// enabled returns the hooks of the module named name, as the
// modules.Registry holds them.
func enabled(name string, hooks ...common.Hook) []common.Hook {
	out := make([]common.Hook, len(hooks))
	for i, h := range hooks {
		out[i] = modules.Hook{Module: name, Hook: h}
	}
	return out
}

type result struct {
	code           int
	stdout, stderr string
}

// fakeAgent and testEventName are the agent dialect and event the dispatch
// tests register their hooks under.
const (
	fakeAgent     = "fake"
	testEventName = "TestEvent"
)

func run(t *testing.T, c *config.Config, stdin string) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), Request{Root: "/repo", Config: c, Agent: fakeAgent, Event: testEventName},
		Streams{In: strings.NewReader(stdin), Out: &stdout, Err: &stderr})
	return result{code, stdout.String(), stderr.String()}
}

func TestRun_decodesOnceAndInvokesEveryHook(t *testing.T) {
	decodeCalls.Store(0)
	var calls atomic.Int32
	check := func(_ context.Context, _ common.Env, ev common.Event) (common.Output, error) {
		calls.Add(1)
		if got := ev.(testEvent).raw; got != `{"ok":true}` {
			t.Errorf("event = %q", got)
		}
		return nil, nil
	}
	c := cfg(enabled("a", hook("one", check), hook("two", check)), enabled("b", hook("three", check)))

	got := run(t, c, `{"ok":true}`)
	if got != (result{}) {
		t.Fatalf("result = %+v, want exit 0 and no output", got)
	}
	if decodeCalls.Load() != 1 {
		t.Fatalf("decode calls = %d, want 1", decodeCalls.Load())
	}
	if calls.Load() != 3 {
		t.Fatalf("hook calls = %d, want 3", calls.Load())
	}
}

func TestRun_invokesInModuleOrderThenHookOrder(t *testing.T) {
	var order []string
	rec := func(name string) fakeHook {
		return hook(name, func(context.Context, common.Env, common.Event) (common.Output, error) {
			order = append(order, name)
			return nil, nil
		})
	}
	c := cfg(enabled("a", rec("a1"), rec("a2")), enabled("b", rec("b1")))
	run(t, c, `{}`)
	if got := strings.Join(order, " "); got != "a1 a2 b1" {
		t.Fatalf("order = %s", got)
	}
}

func TestRun_selectsOnlyHooksOfTheRequestedEvent(t *testing.T) {
	var called []string
	rec := func(name, agent, event string) fakeHook {
		return fakeHook{name: name, targets: []common.Target{target(agent, event)}, run: func(context.Context, common.Env, common.Event) (common.Output, error) {
			called = append(called, name)
			return nil, nil
		}}
	}
	multi := fakeHook{name: "multi", targets: []common.Target{target(otherName, "X"), target(fakeAgent, testEventName)}, run: func(context.Context, common.Env, common.Event) (common.Output, error) {
		called = append(called, "multi")
		return nil, nil
	}}
	c := cfg(enabled("a", rec("same", fakeAgent, testEventName), rec("other-agent", otherName, testEventName), rec("other-event", fakeAgent, "Other"), multi))
	if got := run(t, c, `{}`); got != (result{}) {
		t.Fatalf("result = %+v", got)
	}
	if got := strings.Join(called, " "); got != "same multi" {
		t.Fatalf("called = %s, want the hooks that target fake/TestEvent", got)
	}
}

func TestRun_noHandlersDrainsStdinAndWarns(t *testing.T) {
	decodeCalls.Store(0)
	tests := []struct {
		name         string
		cfg          *config.Config
		agent, event string
	}{
		{"nil config", nil, fakeAgent, testEventName},
		{"no modules", cfg(), fakeAgent, testEventName},
		{"module without hooks", cfg(enabled("a")), fakeAgent, testEventName},
		{"other agent", cfg(enabled("a", hook("h", returning(nil)))), otherName, testEventName},
		{"other event", cfg(enabled("a", hook("h", returning(nil)))), fakeAgent, "Unregistered"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := strings.NewReader(`{"x":1}`)
			var stdout, stderr bytes.Buffer
			code := Run(context.Background(), Request{Config: tt.cfg, Agent: tt.agent, Event: tt.event}, Streams{In: in, Out: &stdout, Err: &stderr})
			if code != 0 || stdout.Len() != 0 {
				t.Fatalf("exit = %d, stdout = %q", code, stdout.String())
			}
			if in.Len() != 0 {
				t.Fatalf("stdin left %d bytes unread", in.Len())
			}
			want := fmt.Sprintf("wat hook: %s: warning: no handlers for %q\n", tt.agent, tt.event)
			if stderr.String() != want {
				t.Fatalf("stderr = %q, want %q", stderr.String(), want)
			}
		})
	}
	if decodeCalls.Load() != 0 {
		t.Fatalf("decode calls = %d, want 0", decodeCalls.Load())
	}
}

func TestRun_foldsOutputsAndEncodesOnce(t *testing.T) {
	var encodes atomic.Int32
	c := cfg(enabled("a",
		hook("first", returning(foldOutput{body: "first", encodes: &encodes})),
		hook("second", returning(foldOutput{body: "second", encodes: &encodes, exitCode: 2})),
	))
	got := run(t, c, `{}`)
	if got.code != 2 || got.stdout != "second" {
		t.Fatalf("exit = %d, stdout = %q, want 2 and the later body", got.code, got.stdout)
	}
	if encodes.Load() != 1 {
		t.Fatalf("Encode calls = %d, want 1", encodes.Load())
	}
	if want := "wat hook: fake: merge: body: overwritten by later handler\n"; got.stderr != want {
		t.Fatalf("stderr = %q, want %q", got.stderr, want)
	}
}

func TestRun_skipsNilAndZeroOutputs(t *testing.T) {
	c := cfg(enabled("a",
		hook("nil", returning(nil)),
		hook("zero", returning(foldOutput{})),
		hook("body", returning(foldOutput{body: "kept"})),
		hook("zero again", returning(foldOutput{})),
	))
	if got := run(t, c, `{}`); got != (result{stdout: "kept"}) {
		t.Fatalf("result = %+v", got)
	}
}

func TestRun_zeroOutputWritesNothing(t *testing.T) {
	c := cfg(enabled("a", hook("zero", returning(foldOutput{}))))
	if got := run(t, c, `{}`); got != (result{}) {
		t.Fatalf("result = %+v", got)
	}
}

func TestRun_bodyOnStderr(t *testing.T) {
	c := cfg(enabled("a", hook("h", returning(foldOutput{body: "keep working\n", exitCode: 2, bodyOnStderr: true}))))
	got := run(t, c, `{}`)
	if got != (result{code: 2, stderr: "keep working\n"}) {
		t.Fatalf("result = %+v, want the body on stderr only", got)
	}
}

func TestRun_exitCodeWithoutBody(t *testing.T) {
	c := cfg(enabled("a", hook("h", returning(foldOutput{stop: true, exitCode: 2}))))
	if got := run(t, c, `{}`); got != (result{code: 2}) {
		t.Fatalf("result = %+v", got)
	}
}

func TestRun_stopSkipsLaterHooks(t *testing.T) {
	var later atomic.Int32
	c := cfg(
		enabled("a", hook("deny", returning(foldOutput{body: "deny", stop: true}))),
		enabled("b", hook("later", func(context.Context, common.Env, common.Event) (common.Output, error) {
			later.Add(1)
			return foldOutput{body: "later"}, nil
		})),
	)
	got := run(t, c, `{}`)
	if got != (result{stdout: "deny"}) || later.Load() != 0 {
		t.Fatalf("result = %+v, later calls = %d", got, later.Load())
	}
}

func TestRun_stopFollowUpsAllRunAndJoinTheirReasons(t *testing.T) {
	var calls atomic.Int32
	followUp := func(reason string) fakeHook {
		return hook(reason, func(context.Context, common.Env, common.Event) (common.Output, error) {
			calls.Add(1)
			return stopevent.FollowUp(reason).(common.Output), nil
		})
	}
	c := cfg(
		enabled("a", followUp("first reason")),
		enabled("b", followUp("second reason")),
	)
	got := run(t, c, `{}`)
	const want = `{"decision":"block","reason":"first reason\n\nsecond reason"}`
	if calls.Load() != 2 || got.code != 0 || got.stderr != "" || strings.TrimSpace(got.stdout) != want {
		t.Fatalf("hook calls = %d, result = %+v, want both to run and the output %s", calls.Load(), got, want)
	}
}

func TestRun_failuresExitOne(t *testing.T) {
	boom := func(context.Context, common.Env, common.Event) (common.Output, error) {
		return foldOutput{body: "ignored"}, errors.New("boom")
	}
	badDecode := fakeHook{name: badName, targets: []common.Target{{Agent: fakeAgent, Event: testEventName, Decode: func([]byte) (common.Event, error) {
		return nil, errors.New("not json")
	}}}, run: returning(nil)}
	tests := []struct {
		name  string
		cfg   *config.Config
		stdin string
		want  string
	}{
		{"hook error", cfg(enabled("a", hook("h", boom))), `{}`, "module a: TestEvent: boom"},
		{"empty stdin", cfg(enabled("a", hook("h", returning(nil)))), ``, "empty stdin"},
		{"decode error", cfg(enabled("a", badDecode)), `{}`, "decode: not json"},
		{
			"merge type mismatch",
			cfg(enabled("a", hook("one", returning(foldOutput{body: "a"})), hook("two", returning(otherOutput{body: "b"})))),
			`{}`,
			"merge type mismatch",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := run(t, tt.cfg, tt.stdin)
			if got.code != 1 || got.stdout != "" || !strings.Contains(got.stderr, tt.want) {
				t.Fatalf("result = %+v, want exit 1 and stderr containing %q", got, tt.want)
			}
		})
	}
}

func TestRun_hookErrorStopsLaterHooks(t *testing.T) {
	var later atomic.Int32
	c := cfg(enabled("a",
		hook(badName, func(context.Context, common.Env, common.Event) (common.Output, error) {
			return nil, errors.New("boom")
		}),
		hook("later", func(context.Context, common.Env, common.Event) (common.Output, error) {
			later.Add(1)
			return nil, nil
		}),
	))
	if got := run(t, c, `{}`); got.code != 1 || later.Load() != 0 {
		t.Fatalf("result = %+v, later calls = %d", got, later.Load())
	}
}

func TestRun_stdoutWriteFailure(t *testing.T) {
	c := cfg(enabled("a", hook("h", returning(foldOutput{body: "x"}))))
	var stderr bytes.Buffer
	code := Run(context.Background(), Request{Config: c, Agent: fakeAgent, Event: testEventName},
		Streams{In: strings.NewReader(`{}`), Out: failingWriter{}, Err: &stderr})
	if code != 1 || !strings.Contains(stderr.String(), "write stdout") {
		t.Fatalf("exit = %d, stderr = %q", code, stderr.String())
	}
}
