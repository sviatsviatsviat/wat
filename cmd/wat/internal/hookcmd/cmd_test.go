package hookcmd

import (
	"bytes"
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"

	"github.com/sviatsviatsviat/wat/internal/core/runner"
)

func hooksOf(owner, event string) func(string) []hooks.Hook {
	return func(agent string) []hooks.Hook {
		if agent != owner {
			return nil
		}
		return []hooks.Hook{{Target: hooks.Target{Event: event}}}
	}
}

func TestRun(t *testing.T) {
	const alpha, stop = "alpha", "Stop"
	const required = "wat hook: --agent and --event are required"
	tests := []struct {
		name, agent, event string
		failClosed, ran    bool
		exit, code         int
		wantErr            string
	}{
		{name: "space around the flags is ignored", agent: " alpha ", event: " Stop ", ran: true},
		{name: "the runner's code is the command's", agent: alpha, event: stop, failClosed: true, ran: true, exit: 2, code: 2},
		{name: "unknown agent", agent: "delta", event: stop, wantErr: `wat hook: unknown agent dialect "delta"`},
		{name: "no agent", event: stop, wantErr: required},
		{name: "no event", agent: alpha, event: " ", wantErr: required},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			var calls []runner.Call
			var code int
			var reported bool
			run := func(_ context.Context, call runner.Call) int {
				calls = append(calls, call)
				return tt.exit
			}
			deps := Deps{
				GetRunner: func(agent string) (runner.Runner, bool) { return run, agent == alpha },
				SetResult: func(result int) {
					code, reported = result, true
				},
				Root:     "/repo",
				GetHooks: hooksOf(alpha, stop),
				Stdin:    strings.NewReader(""),
				Stdout:   &stdout,
				Stderr:   &stderr,
			}
			cmd := New(deps)
			cmd.Agent, cmd.Event, cmd.FailClosed = tt.agent, tt.event, tt.failClosed

			err := cmd.Run()
			var gotErr string
			if err != nil {
				gotErr = err.Error()
			}
			if code != tt.code || gotErr != tt.wantErr || stdout.Len() != 0 || stderr.Len() != 0 {
				t.Fatalf("exit = %d, error = %v, stdout = %q, stderr = %q", code, err, stdout.String(), stderr.String())
			}
			var want []runner.Call
			if tt.ran {
				want = []runner.Call{{
					Root: deps.Root, Hooks: []hooks.Hook{{Target: hooks.Target{Event: stop}}}, Event: stop, FailClosed: tt.failClosed,
					Stdin: deps.Stdin, Stdout: deps.Stdout, Stderr: deps.Stderr,
				}}
			}
			if !reflect.DeepEqual(calls, want) || reported != tt.ran {
				t.Fatalf("runner calls = %#v, result reported = %t, want %#v and %t", calls, reported, want, tt.ran)
			}
		})
	}
}

func TestRun_passesTheWorkTreeLookup(t *testing.T) {
	const agent, event = "alpha", "Stop"
	var got func(context.Context, string) (string, error)
	deps := Deps{
		GetRunner: func(string) (runner.Runner, bool) {
			return func(_ context.Context, call runner.Call) int { got = call.WorkTree; return 0 }, true
		},
		SetResult: func(int) {},
		WorkTree:  func(context.Context, string) (string, error) { return "/work", nil },
		GetHooks:  hooksOf(agent, event),
		Stdin:     strings.NewReader(""),
	}
	cmd := New(deps)
	cmd.Agent, cmd.Event = agent, event

	if err := cmd.Run(); err != nil || got == nil {
		t.Fatalf("error = %v, runner got a work tree lookup = %t", err, got != nil)
	}
	if top, err := got(context.Background(), "/x"); err != nil || top != "/work" {
		t.Fatalf("lookup = %q, %v, want /work", top, err)
	}
}
