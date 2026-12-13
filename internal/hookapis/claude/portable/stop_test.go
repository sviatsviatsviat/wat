package portable

import (
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/stop/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	portablesubagentstop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
)

func TestMapStop(t *testing.T) {
	got := mapStop(stopevent.Event{
		Envelope:         event.Envelope{SessionID: "s1", Cwd: "/w", TranscriptPath: transcript},
		StopActiveFields: event.StopActiveFields{StopHookActive: true, LastAssistantMessage: lastMessage},
	})

	want := &portablestop.Event{
		Envelope: model.Envelope{Agent: agentClaude, Name: "Stop", Session: "s1", Cwd: "/w", TranscriptPath: transcript},
		Turn:     &model.TurnEnd{StopHookActive: true, LastAssistantMessage: lastMessage},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("event = %+v, turn = %+v, want %+v", got, got.Turn, want)
	}
}

func TestMapSubagentStop(t *testing.T) {
	got := mapSubagentStop(subagentstop.Event{
		Envelope:         event.Envelope{SessionID: "s1", Cwd: "/w", TranscriptPath: transcript, AgentID: "a1", AgentType: "Explore"},
		StopActiveFields: event.StopActiveFields{StopHookActive: true, LastAssistantMessage: lastMessage},
	})

	want := &portablesubagentstop.Event{Event: portablestop.Event{
		Envelope: model.Envelope{Agent: agentClaude, Name: "SubagentStop", Session: "s1", Cwd: "/w", TranscriptPath: transcript},
		Turn:     &model.TurnEnd{StopHookActive: true, LastAssistantMessage: lastMessage},
		Subagent: &model.Subagent{ID: "a1", Type: "Explore", Summary: lastMessage},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("event = %+v, turn = %+v, subagent = %+v, want %+v", got, got.Turn, got.Subagent, want)
	}
}
