package dispatch

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
)

type testEvent struct{ raw string }

func (testEvent) EventName() string { return "TestEvent" }

// foldOutput is an output whose body is overwritten by a later one.
type foldOutput struct {
	body         string
	stop         bool
	encodes      *atomic.Int32
	exitCode     int
	bodyOnStderr bool
}

func (o foldOutput) IsZero() bool { return o.body == "" && !o.stop }

func (o foldOutput) Encode() ([]byte, int, error) {
	if o.encodes != nil {
		o.encodes.Add(1)
	}
	return []byte(o.body), o.exitCode, nil
}

func (o foldOutput) BodyOnStderr() bool { return o.bodyOnStderr }

func (o foldOutput) Merge(other hookkit.Output) (hookkit.Output, []string, error) {
	b, ok := other.(foldOutput)
	if !ok {
		return nil, nil, fmt.Errorf("merge type mismatch: want foldOutput, got %T", other)
	}
	out := o
	var warnings []string
	if o.body != "" && b.body != "" {
		warnings = append(warnings, "body: overwritten by later handler")
	}
	if b.body != "" {
		out.body = b.body
	}
	if b.encodes != nil {
		out.encodes = b.encodes
	}
	out.exitCode = max(out.exitCode, b.exitCode)
	out.stop = o.stop || b.stop
	out.bodyOnStderr = o.bodyOnStderr || b.bodyOnStderr
	return out, warnings, nil
}

func (o foldOutput) Stop() bool { return o.stop }

type otherOutput struct{ body string }

func (o otherOutput) IsZero() bool                 { return o.body == "" }
func (o otherOutput) Encode() ([]byte, int, error) { return []byte(o.body), 0, nil }
func (o otherOutput) Stop() bool                   { return false }
func (o otherOutput) Merge(hookkit.Output) (hookkit.Output, []string, error) {
	return nil, nil, fmt.Errorf("merge type mismatch: want otherOutput, got %T", o)
}

// fakeHook is a module.Hook that targets the given events and calls run.
type fakeHook struct {
	name    string
	targets []hookkit.Target
	run     func(ctx context.Context, env module.Env, ev hookkit.Event) (hookkit.Output, error)
}

func (h fakeHook) HookName() string          { return h.name }
func (fakeHook) HookSummary() string         { return "" }
func (h fakeHook) Targets() []hookkit.Target { return h.targets }
func (h fakeHook) Invoke(ctx context.Context, env module.Env, _ hookkit.Target, ev hookkit.Event) (hookkit.Output, error) {
	return h.run(ctx, env, ev)
}

// decodes counts the calls of the decoder of the target made by target.
var decodeCalls atomic.Int32

func target(agent, event string) hookkit.Target {
	return hookkit.Target{Agent: agent, Event: event, Decode: func(raw []byte) (hookkit.Event, error) {
		decodeCalls.Add(1)
		return testEvent{raw: string(raw)}, nil
	}}
}

func returning(out hookkit.Output) func(context.Context, module.Env, hookkit.Event) (hookkit.Output, error) {
	return func(context.Context, module.Env, hookkit.Event) (hookkit.Output, error) { return out, nil }
}

func hook(name string, run func(context.Context, module.Env, hookkit.Event) (hookkit.Output, error)) fakeHook {
	return fakeHook{name: name, targets: []hookkit.Target{target("fake", "TestEvent")}, run: run}
}

func cfg(mods ...config.Enabled) *config.Config { return &config.Config{Modules: mods} }

func enabled(name string, hooks ...module.Hook) config.Enabled {
	return config.Enabled{Module: module.Module{Name: name}, Hooks: hooks}
}

type result struct {
	code           int
	stdout, stderr string
}

func run(t *testing.T, c *config.Config, agent, event, stdin string) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), Request{Root: "/repo", Config: c, Agent: agent, Event: event},
		Streams{In: strings.NewReader(stdin), Out: &stdout, Err: &stderr})
	return result{code, stdout.String(), stderr.String()}
}

func TestRun_decodesOnceAndInvokesEveryHook(t *testing.T) {
	decodeCalls.Store(0)
	var calls atomic.Int32
	check := func(_ context.Context, _ module.Env, ev hookkit.Event) (hookkit.Output, error) {
		calls.Add(1)
		if got := ev.(testEvent).raw; got != `{"ok":true}` {
			t.Errorf("event = %q", got)
		}
		return nil, nil
	}
	c := cfg(enabled("a", hook("one", check), hook("two", check)), enabled("b", hook("three", check)))

	got := run(t, c, "fake", "TestEvent", `{"ok":true}`)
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
		return hook(name, func(context.Context, module.Env, hookkit.Event) (hookkit.Output, error) {
			order = append(order, name)
			return nil, nil
		})
	}
	c := cfg(enabled("a", rec("a1"), rec("a2")), enabled("b", rec("b1")))
	run(t, c, "fake", "TestEvent", `{}`)
	if got := strings.Join(order, " "); got != "a1 a2 b1" {
		t.Fatalf("order = %s", got)
	}
}

func TestRun_selectsOnlyHooksOfTheRequestedEvent(t *testing.T) {
	var called []string
	rec := func(name, agent, event string) fakeHook {
		return fakeHook{name: name, targets: []hookkit.Target{target(agent, event)}, run: func(context.Context, module.Env, hookkit.Event) (hookkit.Output, error) {
			called = append(called, name)
			return nil, nil
		}}
	}
	multi := fakeHook{name: "multi", targets: []hookkit.Target{target("other", "X"), target("fake", "TestEvent")}, run: func(context.Context, module.Env, hookkit.Event) (hookkit.Output, error) {
		called = append(called, "multi")
		return nil, nil
	}}
	c := cfg(enabled("a", rec("same", "fake", "TestEvent"), rec("other-agent", "other", "TestEvent"), rec("other-event", "fake", "Other"), multi))
	if got := run(t, c, "fake", "TestEvent", `{}`); got != (result{}) {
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
		{"nil config", nil, "fake", "TestEvent"},
		{"no modules", cfg(), "fake", "TestEvent"},
		{"module without hooks", cfg(enabled("a")), "fake", "TestEvent"},
		{"other agent", cfg(enabled("a", hook("h", returning(nil)))), "other", "TestEvent"},
		{"other event", cfg(enabled("a", hook("h", returning(nil)))), "fake", "Unregistered"},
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
	got := run(t, c, "fake", "TestEvent", `{}`)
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
	if got := run(t, c, "fake", "TestEvent", `{}`); got != (result{stdout: "kept"}) {
		t.Fatalf("result = %+v", got)
	}
}

func TestRun_zeroOutputWritesNothing(t *testing.T) {
	c := cfg(enabled("a", hook("zero", returning(foldOutput{}))))
	if got := run(t, c, "fake", "TestEvent", `{}`); got != (result{}) {
		t.Fatalf("result = %+v", got)
	}
}

func TestRun_bodyOnStderr(t *testing.T) {
	c := cfg(enabled("a", hook("h", returning(foldOutput{body: "keep working\n", exitCode: 2, bodyOnStderr: true}))))
	got := run(t, c, "fake", "TestEvent", `{}`)
	if got != (result{code: 2, stderr: "keep working\n"}) {
		t.Fatalf("result = %+v, want the body on stderr only", got)
	}
}

func TestRun_exitCodeWithoutBody(t *testing.T) {
	c := cfg(enabled("a", hook("h", returning(foldOutput{stop: true, exitCode: 2}))))
	if got := run(t, c, "fake", "TestEvent", `{}`); got != (result{code: 2}) {
		t.Fatalf("result = %+v", got)
	}
}

func TestRun_stopSkipsLaterHooks(t *testing.T) {
	var later atomic.Int32
	c := cfg(
		enabled("a", hook("deny", returning(foldOutput{body: "deny", stop: true}))),
		enabled("b", hook("later", func(context.Context, module.Env, hookkit.Event) (hookkit.Output, error) {
			later.Add(1)
			return foldOutput{body: "later"}, nil
		})),
	)
	got := run(t, c, "fake", "TestEvent", `{}`)
	if got != (result{stdout: "deny"}) || later.Load() != 0 {
		t.Fatalf("result = %+v, later calls = %d", got, later.Load())
	}
}

func TestRun_failuresExitOne(t *testing.T) {
	boom := func(context.Context, module.Env, hookkit.Event) (hookkit.Output, error) {
		return foldOutput{body: "ignored"}, errors.New("boom")
	}
	badDecode := fakeHook{name: "bad", targets: []hookkit.Target{{Agent: "fake", Event: "TestEvent", Decode: func([]byte) (hookkit.Event, error) {
		return nil, errors.New("not json")
	}}}, run: returning(nil)}
	tests := []struct {
		name  string
		cfg   *config.Config
		stdin string
		want  string
	}{
		{"hook error", cfg(enabled("a", hook("h", boom))), `{}`, "hook h: boom"},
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
			got := run(t, tt.cfg, "fake", "TestEvent", tt.stdin)
			if got.code != 1 || got.stdout != "" || !strings.Contains(got.stderr, tt.want) {
				t.Fatalf("result = %+v, want exit 1 and stderr containing %q", got, tt.want)
			}
		})
	}
}

func TestRun_hookErrorStopsLaterHooks(t *testing.T) {
	var later atomic.Int32
	c := cfg(enabled("a",
		hook("bad", func(context.Context, module.Env, hookkit.Event) (hookkit.Output, error) {
			return nil, errors.New("boom")
		}),
		hook("later", func(context.Context, module.Env, hookkit.Event) (hookkit.Output, error) {
			later.Add(1)
			return nil, nil
		}),
	))
	if got := run(t, c, "fake", "TestEvent", `{}`); got.code != 1 || later.Load() != 0 {
		t.Fatalf("result = %+v, later calls = %d", got, later.Load())
	}
}

func TestRun_stdoutWriteFailure(t *testing.T) {
	c := cfg(enabled("a", hook("h", returning(foldOutput{body: "x"}))))
	var stderr bytes.Buffer
	code := Run(context.Background(), Request{Config: c, Agent: "fake", Event: "TestEvent"},
		Streams{In: strings.NewReader(`{}`), Out: failingWriter{}, Err: &stderr})
	if code != 1 || !strings.Contains(stderr.String(), "write stdout") {
		t.Fatalf("exit = %d, stderr = %q", code, stderr.String())
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }
