package module

import (
	"context"
	"errors"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

type fakeEnv struct{}

func (fakeEnv) Root() string                              { return "/repo" }
func (fakeEnv) Checks(context.Context) ([]Finding, error) { return nil, nil }

var testTarget = hookkit.Target{Agent: "test", Event: "Ping"}

type pingEvent struct{ N int }

func (pingEvent) EventName() string      { return "Ping" }
func (pingEvent) Target() hookkit.Target { return testTarget }

type otherEvent struct{}

func (otherEvent) EventName() string { return "Other" }

// pingOutput is an interface-typed output, like most native outputs.
type pingOutput interface {
	hookkit.Output
	isPing()
}

// textOutput is a pointer-typed output, as the plain result structs will be.
type textOutput struct{ text string }

func (*textOutput) isPing()                      {}
func (*textOutput) IsZero() bool                 { return false }
func (*textOutput) Stop() bool                   { return false }
func (*textOutput) Encode() ([]byte, int, error) { return []byte("x"), 0, nil }
func (o *textOutput) Merge(hookkit.Output) (hookkit.Output, []string, error) {
	return o, nil, nil
}

// mapOutput is an interface-held value whose dynamic type is not comparable.
type mapOutput struct{ m map[string]string }

func (mapOutput) isPing()                      {}
func (mapOutput) IsZero() bool                 { return false }
func (mapOutput) Stop() bool                   { return false }
func (mapOutput) Encode() ([]byte, int, error) { return nil, 0, nil }
func (o mapOutput) Merge(hookkit.Output) (hookkit.Output, []string, error) {
	return o, nil, nil
}

var (
	_ Hook = ResultHook[pingEvent, pingOutput]{}
	_ Hook = ResultHook[pingEvent, *textOutput]{}
	_ Hook = ObserveHook[pingEvent]{}
)

func TestResultHook_Targets(t *testing.T) {
	h := ResultHook[pingEvent, pingOutput]{Name: "ping", Summary: "pings"}
	if h.HookName() != "ping" || h.HookSummary() != "pings" {
		t.Fatalf("HookName = %q, HookSummary = %q", h.HookName(), h.HookSummary())
	}
	got := h.Targets()
	if len(got) != 1 || got[0].Agent != testTarget.Agent || got[0].Event != testTarget.Event {
		t.Fatalf("Targets = %+v", got)
	}
}

func TestObserveHook_Summary(t *testing.T) {
	if got := (ObserveHook[pingEvent]{Name: "log", Summary: "logs"}).HookSummary(); got != "logs" {
		t.Fatalf("HookSummary = %q", got)
	}
}

func TestResultHook_Invoke_interfaceOutput(t *testing.T) {
	boom := errors.New("boom")
	want := mapOutput{m: map[string]string{"k": "v"}}
	tests := []struct {
		name    string
		run     func(context.Context, Env, pingEvent) (pingOutput, error)
		event   hookkit.Event
		wantOut hookkit.Output
		wantErr error
		anyErr  bool
	}{
		{name: "success returns the output", run: func(context.Context, Env, pingEvent) (pingOutput, error) { return want, nil }, event: pingEvent{N: 1}, wantOut: want},
		{name: "nil output is a nil interface", run: func(context.Context, Env, pingEvent) (pingOutput, error) { return nil, nil }, event: pingEvent{N: 1}},
		{name: "run error drops the output", run: func(context.Context, Env, pingEvent) (pingOutput, error) { return want, boom }, event: pingEvent{N: 1}, wantErr: boom},
		{name: "nil Run is an error", event: pingEvent{N: 1}, anyErr: true},
		{
			name: "another event type is an error",
			run: func(context.Context, Env, pingEvent) (pingOutput, error) {
				t.Fatal("Run must not be called")
				return nil, nil
			},
			event:  otherEvent{},
			anyErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got pingEvent
			run := tt.run
			if run != nil && tt.wantOut != nil {
				inner := tt.run
				run = func(ctx context.Context, env Env, e pingEvent) (pingOutput, error) {
					got = e
					return inner(ctx, env, e)
				}
			}
			out, err := ResultHook[pingEvent, pingOutput]{Name: "ping", Run: run}.Invoke(context.Background(), fakeEnv{}, testTarget, tt.event)
			checkErr(t, err, tt.wantErr, tt.anyErr)
			if tt.wantOut == nil {
				if out != nil {
					t.Fatalf("output = %#v, want a nil interface", out)
				}
				return
			}
			o, ok := out.(mapOutput)
			if !ok || o.m["k"] != "v" {
				t.Fatalf("output = %#v, want %#v", out, tt.wantOut)
			}
			if got.N != 1 {
				t.Fatalf("Run got %+v", got)
			}
		})
	}
}

func TestResultHook_Invoke_pointerOutput(t *testing.T) {
	run := func(out *textOutput, err error) func(context.Context, Env, pingEvent) (*textOutput, error) {
		return func(context.Context, Env, pingEvent) (*textOutput, error) { return out, err }
	}
	invoke := func(out *textOutput, err error) (hookkit.Output, error) {
		return ResultHook[pingEvent, *textOutput]{Name: "ping", Run: run(out, err)}.Invoke(context.Background(), fakeEnv{}, testTarget, pingEvent{})
	}
	out, err := invoke(&textOutput{text: "hi"}, nil)
	if err != nil || out == nil || out.(*textOutput).text != "hi" {
		t.Fatalf("out = %#v, err = %v", out, err)
	}
	out, err = invoke(nil, nil)
	if err != nil || out != nil {
		t.Fatalf("a nil pointer must become a nil interface, got %#v, err = %v", out, err)
	}
}

func TestObserveHook_Invoke(t *testing.T) {
	boom := errors.New("boom")
	var got pingEvent
	tests := []struct {
		name    string
		run     func(context.Context, Env, pingEvent) error
		event   hookkit.Event
		wantErr error
		anyErr  bool
	}{
		{name: "success", run: func(_ context.Context, _ Env, e pingEvent) error { got = e; return nil }, event: pingEvent{N: 7}},
		{name: "run error is returned", run: func(context.Context, Env, pingEvent) error { return boom }, event: pingEvent{}, wantErr: boom},
		{name: "nil Run is an error", event: pingEvent{}, anyErr: true},
		{name: "another event type is an error", run: func(context.Context, Env, pingEvent) error { return nil }, event: otherEvent{}, anyErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := ObserveHook[pingEvent]{Name: "log", Run: tt.run}
			if len(h.Targets()) != 1 || h.Targets()[0].Event != "Ping" || h.HookName() != "log" {
				t.Fatalf("Targets = %+v, HookName = %q", h.Targets(), h.HookName())
			}
			out, err := h.Invoke(context.Background(), fakeEnv{}, testTarget, tt.event)
			checkErr(t, err, tt.wantErr, tt.anyErr)
			if out != nil {
				t.Fatalf("output = %#v, want nil", out)
			}
		})
	}
	if got.N != 7 {
		t.Fatalf("Run got %+v", got)
	}
}

func checkErr(t *testing.T, err, want error, anyErr bool) {
	t.Helper()
	switch {
	case anyErr:
		if err == nil {
			t.Fatal("expected an error")
		}
	case want != nil:
		if !errors.Is(err, want) {
			t.Fatalf("err = %v, want %v", err, want)
		}
	case err != nil:
		t.Fatal(err)
	}
}
