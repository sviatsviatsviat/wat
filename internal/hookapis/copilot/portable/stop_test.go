package portable

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/agentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	portablesubagentstop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
)

const (
	agentCopilot = "copilot"
	transcript   = "/t.jsonl"
	endTurn      = "end_turn"
	taskAgent    = "task"
	lastMessage  = "done"
	targetStop   = "copilot/Stop"
)

func TestMapAgentStop(t *testing.T) {
	main := agentstop.Event{
		Envelope:       event.Envelope{SessionID: "s1", Cwd: "/w", TranscriptPath: transcript},
		StopReason:     endTurn,
		StopHookActive: true,
	}
	scoped := main
	scoped.AgentName = taskAgent
	envelope := model.Envelope{Agent: agentCopilot, Name: "Stop", Session: "s1", Cwd: "/w", TranscriptPath: transcript}
	turn := &model.TurnEnd{Status: endTurn, StopHookActive: true}
	tests := []struct {
		name      string
		got, want any
	}{
		{name: "stop of the main agent", got: mapAgentStop(main), want: &portablestop.Event{Envelope: envelope, Turn: turn}},
		{name: "stop skips a subagent", got: mapAgentStop(scoped), want: (*portablestop.Event)(nil)},
		{name: "subagent stop of a subagent", got: mapAgentStopAsSubagent(scoped), want: &portablesubagentstop.Event{Event: portablestop.Event{Envelope: envelope, Turn: turn, Subagent: &model.Subagent{Type: taskAgent, Status: endTurn}}}},
		{name: "subagent stop skips the main agent", got: mapAgentStopAsSubagent(main), want: (*portablesubagentstop.Event)(nil)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !reflect.DeepEqual(tt.got, tt.want) {
				t.Fatalf("event = %+v, want %+v", tt.got, tt.want)
			}
		})
	}
}

func TestMapSubagentStop(t *testing.T) {
	in := subagentstop.Event{
		Envelope:             event.Envelope{SessionID: "s1", Cwd: "/w", TranscriptPath: transcript},
		StopReason:           endTurn,
		LastAssistantMessage: lastMessage,
	}
	in.AgentName = taskAgent

	want := &portablesubagentstop.Event{Event: portablestop.Event{
		Envelope: model.Envelope{Agent: agentCopilot, Name: "SubagentStop", Session: "s1", Cwd: "/w", TranscriptPath: transcript},
		Turn:     &model.TurnEnd{Status: endTurn, LastAssistantMessage: lastMessage},
		Subagent: &model.Subagent{Type: taskAgent, Status: endTurn, Summary: lastMessage},
	}}
	if got := mapSubagentStop(in); !reflect.DeepEqual(got, want) {
		t.Fatalf("event = %+v, want %+v", got, want)
	}
}

func TestSubagentStop(t *testing.T) {
	var got []string
	for _, h := range subagentStop(common.Hook{}) {
		got = append(got, fmt.Sprintf("%s/%s", h.Target.Agent, h.Target.Event))
	}
	if want := []string{"copilot/SubagentStop", targetStop}; !slices.Equal(got, want) {
		t.Fatalf("Targets = %v, want %v", got, want)
	}
}
