package portable_test

import (
	"context"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func TestSubagentStopTarget(t *testing.T) {
	got := portable.SubagentStopTarget()
	if got.Agent != agentPortable || got.Event != "SubagentStop" {
		t.Fatalf("SubagentStopTarget = %+v", got)
	}
}

func TestNewSubagentStopHook(t *testing.T) {
	var got portable.StopEvent
	hook := portable.NewSubagentStopHook(func(_ context.Context, _ hooks.Env, e portable.StopEvent) (*portable.StopResult, error) {
		got = e
		return nil, nil
	})
	agent := &portable.Subagent{ID: "a1"}

	out, err := hook.Run(context.Background(), hooks.Env{}, portable.SubagentStopEvent{StopEvent: portable.StopEvent{Subagent: agent}})

	if out != nil || err != nil || got.Subagent != agent {
		t.Fatalf("Run = %v, %v, run got %+v", out, err, got)
	}
}

func TestNewSubagentStopHook_nilRun(t *testing.T) {
	if _, err := portable.NewSubagentStopHook(nil).Run(context.Background(), hooks.Env{}, portable.SubagentStopEvent{}); err == nil {
		t.Fatal("Run with a nil run = nil error, want an error")
	}
}
