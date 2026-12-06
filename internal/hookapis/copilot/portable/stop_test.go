package portable

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/subagentstop"
)

func TestMapAgentStop_StopHookActive(t *testing.T) {
	ev := MapAgentStop(agentstop.Event{
		StopReason:     "end_turn",
		StopHookActive: true,
	})
	if ev.Turn == nil || !ev.Turn.StopHookActive || ev.Turn.Status != "end_turn" {
		t.Fatalf("Turn=%+v", ev.Turn)
	}
	if ev.Subagent != nil {
		t.Fatalf("Subagent=%+v, want nil", ev.Subagent)
	}
}

func TestMapAgentStopAsSubagent_StopHookActive(t *testing.T) {
	hook := agentstop.Event{
		StopReason:     "end_turn",
		StopHookActive: true,
	}
	hook.AgentName = "task"
	ev := MapAgentStopAsSubagent(hook)
	if ev.Turn == nil || !ev.Turn.StopHookActive || ev.Turn.Status != "end_turn" {
		t.Fatalf("Turn=%+v", ev.Turn)
	}
	if ev.Subagent == nil || ev.Subagent.Type != "task" {
		t.Fatalf("Subagent=%+v", ev.Subagent)
	}
}

func TestMapAgentStop_routesBySubagentScope(t *testing.T) {
	main := agentstop.Event{StopReason: "end_turn"}
	scoped := agentstop.Event{StopReason: "end_turn"}
	scoped.AgentName = "task"

	if MapAgentStop(main) == nil || MapAgentStopAsSubagent(main) != nil {
		t.Fatal("a main-agent Stop must map only as Stop")
	}
	if MapAgentStop(scoped) != nil || MapAgentStopAsSubagent(scoped) == nil {
		t.Fatal("a subagent-scoped Stop must map only as SubagentStop")
	}
}

func TestMapSubagentStop_LastAssistantMessage(t *testing.T) {
	hook := subagentstop.Event{
		StopReason:           "end_turn",
		LastAssistantMessage: "full final subagent response",
	}
	hook.AgentName = "task"
	ev := MapSubagentStop(hook)
	if ev.Turn == nil || ev.Turn.Status != "end_turn" || ev.Turn.LastAssistantMessage != "full final subagent response" {
		t.Fatalf("Turn=%+v", ev.Turn)
	}
	if ev.Subagent == nil || ev.Subagent.Type != "task" || ev.Subagent.Summary != "full final subagent response" {
		t.Fatalf("Subagent=%+v", ev.Subagent)
	}
}
