package hookcmd

import (
	"errors"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

type invocation struct {
	Agent, Event string
	FailClosed   bool
}

func (i invocation) run(t *testing.T, deps Deps) int {
	t.Helper()
	deps.Agents = hooktest.FakeAgents()
	cmd := New(deps)
	cmd.Agent, cmd.Event, cmd.FailClosed = i.Agent, i.Event, i.FailClosed
	err := cmd.Run()
	if err == nil {
		return 0
	}
	var code shared.Status
	if !errors.As(err, &code) {
		t.Fatalf("Run = %v, want a shared.Status", err)
	}
	return int(code)
}
