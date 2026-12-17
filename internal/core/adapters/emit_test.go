package adapters

import (
	"context"
	"errors"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

type nativeEvent struct{ covered bool }

type sourceEvent struct{}

type sourceResult struct{ answer string }

type otherResult struct{}

var sourceTarget = hooks.Target{Agent: "source", Event: "Ping"}

func TestEmit(t *testing.T) {
	toEvent := func(n nativeEvent) *sourceEvent {
		if !n.covered {
			return nil
		}
		return &sourceEvent{}
	}
	toOutput := func(r *sourceResult) (string, error) { return "mapped " + r.answer, nil }
	boom := errors.New("boom")
	answering := func(res *sourceResult, err error) hooks.Hook {
		return hooks.NewHook(sourceTarget, func(context.Context, hooks.Env, sourceEvent) (*sourceResult, error) {
			return res, err
		})
	}
	covered := nativeEvent{covered: true}
	tests := []struct {
		name    string
		hook    hooks.Hook
		event   nativeEvent
		wantOut string
		wantErr bool
	}{
		{name: "a result is mapped", hook: answering(&sourceResult{answer: "yes"}, nil), event: covered, wantOut: "mapped yes"},
		{name: "a nil result is no opinion", hook: answering(nil, nil), event: covered},
		{name: "an event the source one does not cover skips the hook", hook: answering(nil, boom)},
		{name: "a hook error is returned", hook: answering(nil, boom), event: covered, wantErr: true},
		{name: "a nil run is an error", hook: hooks.NewHook[sourceEvent, *sourceResult](sourceTarget, nil), event: covered, wantErr: true},
		{
			name: "a result of another type is an error",
			hook: hooks.NewHook(sourceTarget, func(context.Context, hooks.Env, sourceEvent) (*otherResult, error) {
				return &otherResult{}, nil
			}),
			event:   covered,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := Emit(toEvent, toOutput, tt.hook)(context.Background(), hooks.Env{}, tt.event)
			if (err != nil) != tt.wantErr || out != tt.wantOut {
				t.Fatalf("out = %q, err = %v, want out %q and error %t", out, err, tt.wantOut, tt.wantErr)
			}
		})
	}
}
