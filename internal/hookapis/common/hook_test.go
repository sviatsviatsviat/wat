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

var testTarget = Target{Agent: "test", Event: pingEventName, Decode: func([]byte) (Event, error) {
	return pingEvent{}, nil
}}

type pingOutput interface {
	Output
	isPing()
}

func TestNewHook_target(t *testing.T) {
	got := NewHook[pingEvent, pingOutput](nil).Target
	if got.Agent != testTarget.Agent || got.Event != testTarget.Event {
		t.Fatalf("Target = %+v", got)
	}
}

func TestNewHook_interfaceOutput(t *testing.T) {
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
		{name: "nil run is an error", event: pingEvent{N: 1}, anyErr: true},
		{
			name: "another event type is an error",
			run: func(context.Context, Env, pingEvent) (pingOutput, error) {
				t.Fatal("run must not be called")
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
			out, err := NewHook(run).Run(context.Background(), fakeEnv{}, tt.event)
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
				t.Fatalf("run got %+v", got)
			}
		})
	}
}

func TestNewHook_pointerOutput(t *testing.T) {
	run := func(out *textOutput, err error) func(context.Context, Env, pingEvent) (*textOutput, error) {
		return func(context.Context, Env, pingEvent) (*textOutput, error) { return out, err }
	}
	invoke := func(out *textOutput, err error) (Output, error) {
		return NewHook(run(out, err)).Run(context.Background(), fakeEnv{}, pingEvent{})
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

func TestAgentHooks_Of(t *testing.T) {
	hooks := AgentHooks{"alpha": {{Target: Target{Event: pingEventName}}}}
	if got := hooks.Of("Alpha"); len(got) != 1 || got[0].Target.Event != pingEventName {
		t.Fatalf("Of(Alpha) = %+v", got)
	}
	if got := AgentHooks(nil).Of("alpha"); got != nil {
		t.Fatalf("Of on nil = %+v, want none", got)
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
