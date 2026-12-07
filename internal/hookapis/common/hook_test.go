package common

import (
	"context"
	"errors"
	"testing"
)

const (
	otherEventName = "Other"
	pingEventName  = "Ping"
)

var testTarget = Target{Agent: "test", Event: pingEventName}

// pingOutput is an interface-typed output, like most native outputs.
type pingOutput interface {
	Output
	isPing()
}

var (
	_ Hook = ResultHook[pingEvent, pingOutput]{}
	_ Hook = ResultHook[pingEvent, *textOutput]{}
	_ Hook = ObserveHook[pingEvent]{}
)

func TestResultHook_Targets(t *testing.T) {
	got := ResultHook[pingEvent, pingOutput]{}.Targets()
	if len(got) != 1 || got[0].Agent != testTarget.Agent || got[0].Event != testTarget.Event {
		t.Fatalf("Targets = %+v", got)
	}
}

func TestGroup(t *testing.T) {
	ping := ResultHook[pingEvent, pingOutput]{Run: func(context.Context, Env, pingEvent) (pingOutput, error) {
		return mapOutput{m: map[string]string{"k": "v"}}, nil
	}}
	other := stubHook{targets: []Target{{Agent: "claude", Event: otherEventName}}}
	g := Group{other, ping}

	targets := g.Targets()
	if len(targets) != 2 || targets[0].Event != otherEventName || targets[1].Event != pingEventName {
		t.Fatalf("Targets = %+v, want Other then Ping", targets)
	}

	out, err := g.Invoke(context.Background(), fakeEnv{}, testTarget, pingEvent{N: 1})
	if err != nil || out == nil {
		t.Fatalf("Invoke(Ping) = (%v, %v), want the ping output", out, err)
	}

	_, err = g.Invoke(context.Background(), fakeEnv{}, Target{Agent: "claude", Event: "Unknown"}, pingEvent{})
	if err == nil {
		t.Fatal("Invoke of an unhandled target = nil error, want an error")
	}
	if len(Group(nil).Targets()) != 0 {
		t.Fatal("the zero Group has targets")
	}
}

func TestResultHook_Invoke_interfaceOutput(t *testing.T) {
	boom := errors.New("boom")
	want := mapOutput{m: map[string]string{"k": "v"}}
	tests := []struct {
		name    string
		run     func(context.Context, Env, pingEvent) (pingOutput, error)
		event   Event
		wantOut Output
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
			out, err := ResultHook[pingEvent, pingOutput]{Run: run}.Invoke(context.Background(), fakeEnv{}, testTarget, tt.event)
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
	invoke := func(out *textOutput, err error) (Output, error) {
		return ResultHook[pingEvent, *textOutput]{Run: run(out, err)}.Invoke(context.Background(), fakeEnv{}, testTarget, pingEvent{})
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
		event   Event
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
			h := ObserveHook[pingEvent]{Run: tt.run}
			if len(h.Targets()) != 1 || h.Targets()[0].Event != pingEventName {
				t.Fatalf("Targets = %+v", h.Targets())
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
