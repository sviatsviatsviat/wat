package portable

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/subagentstop"
)

const (
	endTurnReason         = "end_turn"
	finalSubagentResponse = "full final subagent response"
	taskAgent             = "task"
)

func TestMapAgentStop_StopHookActive(t *testing.T) {
	ev := MapAgentStop(agentstop.Event{
		StopReason:     endTurnReason,
		StopHookActive: true,
	})
	if ev.Turn == nil || !ev.Turn.StopHookActive || ev.Turn.Status != endTurnReason {
		t.Fatalf("Turn=%+v", ev.Turn)
	}
	if ev.Subagent != nil {
		t.Fatalf("Subagent=%+v, want nil", ev.Subagent)
	}
}

func TestMapAgentStopAsSubagent_StopHookActive(t *testing.T) {
	hook := agentstop.Event{
		StopReason:     endTurnReason,
		StopHookActive: true,
	}
	hook.AgentName = taskAgent
	ev := MapAgentStopAsSubagent(hook)
	if ev.Turn == nil || !ev.Turn.StopHookActive || ev.Turn.Status != endTurnReason {
		t.Fatalf("Turn=%+v", ev.Turn)
	}
	if ev.Subagent == nil || ev.Subagent.Type != taskAgent {
		t.Fatalf("Subagent=%+v", ev.Subagent)
	}
}

func TestMapAgentStop_routesBySubagentScope(t *testing.T) {
	main := agentstop.Event{StopReason: endTurnReason}
	scoped := agentstop.Event{StopReason: endTurnReason}
	scoped.AgentName = taskAgent

	if MapAgentStop(main) == nil || MapAgentStopAsSubagent(main) != nil {
		t.Fatal("a main-agent Stop must map only as Stop")
	}
	if MapAgentStop(scoped) != nil || MapAgentStopAsSubagent(scoped) == nil {
		t.Fatal("a subagent-scoped Stop must map only as SubagentStop")
	}
}

func TestMapSubagentStop_LastAssistantMessage(t *testing.T) {
	hook := subagentstop.Event{
		StopReason:           endTurnReason,
		LastAssistantMessage: finalSubagentResponse,
	}
	hook.AgentName = taskAgent
	ev := MapSubagentStop(hook)
	if ev.Turn == nil || ev.Turn.Status != endTurnReason || ev.Turn.LastAssistantMessage != finalSubagentResponse {
		t.Fatalf("Turn=%+v", ev.Turn)
	}
	if ev.Subagent == nil || ev.Subagent.Type != taskAgent || ev.Subagent.Summary != finalSubagentResponse {
		t.Fatalf("Subagent=%+v", ev.Subagent)
	}
}
