package hookcmd

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestRun(t *testing.T) {
	const alpha, stop = "alpha", "Stop"
	const required = "wat hook: --agent and --event are required\n"
	tests := []struct {
		name, agent, event string
		failClosed, ran    bool
		exit, code         int
		stderr             string
	}{
		{name: "space around the flags is ignored", agent: " alpha ", event: " Stop ", ran: true},
		{name: "the runner's code is the command's", agent: alpha, event: stop, failClosed: true, ran: true, exit: 2, code: 2},
		{name: "unknown agent", agent: "delta", event: stop, code: 1, stderr: `wat hook: unknown agent dialect "delta"` + "\n"},
		{name: "no agent", event: stop, code: 1, stderr: required},
		{name: "no event", agent: alpha, event: " ", code: 1, stderr: required},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			var calls []common.HookCall
			runner := runnerFunc(func(_ context.Context, call common.HookCall) int {
				calls = append(calls, call)
				return tt.exit
			})
			deps := Deps{
				GetRunner: func(agent string) (common.Runner, bool) { return runner, agent == alpha },
				Root:      "/repo",
				Hooks:     []common.Hook{hooktest.Targeting{}},
				Stdin:     strings.NewReader(""),
				Stdout:    &stdout,
				Stderr:    &stderr,
			}
			cmd := New(deps)
			cmd.Agent, cmd.Event, cmd.FailClosed = tt.agent, tt.event, tt.failClosed

			var code shared.Status
			if err := cmd.Run(); err != nil && !errors.As(err, &code) {
				t.Fatalf("Run = %v, want a shared.Status", err)
			}

			if int(code) != tt.code || stdout.Len() != 0 || stderr.String() != tt.stderr {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
			}
			var want []common.HookCall
			if tt.ran {
				want = []common.HookCall{{
					Root: deps.Root, Hooks: deps.Hooks, Event: stop, FailClosed: tt.failClosed,
					Stdin: deps.Stdin, Stdout: deps.Stdout, Stderr: deps.Stderr,
				}}
			}
			if !reflect.DeepEqual(calls, want) {
				t.Fatalf("runner calls = %#v, want %#v", calls, want)
			}
		})
	}
}
