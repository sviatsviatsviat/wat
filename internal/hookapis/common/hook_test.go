package common_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const (
	otherEventName = "Other"
	pingEventName  = "Ping"
	input          = "input"
	response       = "response"
)

var testTarget = common.Target{Agent: "test", Event: pingEventName}

func TestNewHook_target(t *testing.T) {
	got := common.NewHook[string, any](testTarget, nil).Target
	if got != testTarget {
		t.Fatalf("Target = %+v", got)
	}
}

func TestNewHook_interfaceOutput(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name    string
		run     func(context.Context, common.Env, string) (any, error)
		event   any
		wantOut any
		wantErr error
		anyErr  bool
	}{
		{name: "success returns the output", run: func(context.Context, common.Env, string) (any, error) { return response, nil }, event: input, wantOut: response},
		{name: "nil output is a nil interface", run: func(context.Context, common.Env, string) (any, error) { return nil, nil }, event: input},
		{name: "run error drops the output", run: func(context.Context, common.Env, string) (any, error) { return response, boom }, event: input, wantErr: boom},
		{name: "nil run is an error", event: input, anyErr: true},
		{
			name: "another event type is an error",
			run: func(context.Context, common.Env, string) (any, error) {
				t.Fatal("run must not be called")
				return nil, nil
			},
			event:  1,
			anyErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			run := tt.run
			if run != nil && tt.wantOut != nil {
				inner := tt.run
				run = func(ctx context.Context, env common.Env, e string) (any, error) {
					got = e
					return inner(ctx, env, e)
				}
			}
			out, err := common.NewHook(testTarget, run).Run(context.Background(), common.Env{Root: "/repo"}, tt.event)
			checkErr(t, err, tt.wantErr, tt.anyErr)
			if out != tt.wantOut {
				t.Fatalf("output = %#v, want %#v", out, tt.wantOut)
			}
			if tt.wantOut != nil && got != input {
				t.Fatalf("run got %q", got)
			}
		})
	}
}

func TestNewHook_pointerOutput(t *testing.T) {
	invoke := func(out *string) (any, error) {
		run := func(context.Context, common.Env, string) (*string, error) { return out, nil }
		return common.NewHook(testTarget, run).Run(context.Background(), common.Env{Root: "/repo"}, input)
	}
	text := response
	out, err := invoke(&text)
	if err != nil || out != &text {
		t.Fatalf("out = %#v, err = %v", out, err)
	}
	out, err = invoke(nil)
	if err != nil || out != nil {
		t.Fatalf("a nil pointer must become a nil interface, got %#v, err = %v", out, err)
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
