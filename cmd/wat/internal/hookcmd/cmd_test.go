package hookcmd

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

// The empty payload makes every selected hook fail before it is decoded, so
// the exit code and stderr tell which runner ran and with what.
func TestRun(t *testing.T) {
	const alpha, stop = "alpha", "Stop"
	const emptyStdin = "wat hook: empty stdin\n"
	const required = "wat hook: --agent and --event are required\n"
	tests := []struct {
		name, agent, event string
		failClosed         bool
		code               int
		stderr             string
	}{
		{name: "case and space are ignored", agent: " ALPHA ", event: " Stop ", code: 1, stderr: emptyStdin},
		{name: "fail-closed", agent: alpha, event: stop, failClosed: true, code: 2, stderr: emptyStdin},
		{
			name: "event without hooks", agent: alpha, event: "PreToolUse",
			stderr: `wat hook: alpha: warning: no handlers for "PreToolUse"` + "\n",
		},
		{name: "unknown agent", agent: "delta", event: stop, code: 1, stderr: `wat hook: unknown agent dialect "delta"` + "\n"},
		{name: "no agent", event: stop, code: 1, stderr: required},
		{name: "no event", agent: alpha, event: " ", code: 1, stderr: required},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			var agents common.Registry
			agents.Register(common.Agent{Name: alpha}, 2, nil)
			cmd := New(Deps{
				GetRunner: agents.Runner,
				Hooks:     []common.Hook{hooktest.Targeting{{Agent: alpha, Event: stop}}},
				Stdin:     strings.NewReader(""),
				Stdout:    &stdout,
				Stderr:    &stderr,
			})
			cmd.Agent, cmd.Event, cmd.FailClosed = tt.agent, tt.event, tt.failClosed
			var code shared.Status
			if err := cmd.Run(); err != nil && !errors.As(err, &code) {
				t.Fatalf("Run = %v, want a shared.Status", err)
			}
			if int(code) != tt.code || stdout.Len() != 0 || stderr.String() != tt.stderr {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
			}
		})
	}
}
