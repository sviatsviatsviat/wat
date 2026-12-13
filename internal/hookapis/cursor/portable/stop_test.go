package portable

import (
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portablestop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	portablesubagentstop "github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
)

const (
	completed = "completed"
	stopName  = "stop"
)

func TestMapStop(t *testing.T) {
	got := mapStop(stopevent.Event{
		Envelope:  event.Envelope{ConversationID: "c1", Cwd: "/w"},
		Status:    completed,
		LoopCount: 2,
	})

	want := &portablestop.Event{
		Envelope: model.Envelope{Agent: agentCursor, Name: stopName, Session: "c1", Cwd: "/w"},
		Turn:     &model.TurnEnd{Status: completed, LoopCount: 2},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("event = %+v, turn = %+v, want %+v", got, got.Turn, want)
	}
}

func TestMapSubagentStop(t *testing.T) {
	transcript := "/t.txt"
	got := mapSubagentStop(subagentstop.Event{
		Envelope:            event.Envelope{ConversationID: "c1"},
		SubagentFields:      event.SubagentFields{SubagentID: "a1", SubagentType: "explore", Task: "look"},
		Status:              completed,
		Summary:             "done",
		LoopCount:           1,
		AgentTranscriptPath: &transcript,
	})

	want := &portablesubagentstop.Event{Event: portablestop.Event{
		Envelope: model.Envelope{Agent: agentCursor, Name: "subagentStop", Session: "c1"},
		Subagent: &model.Subagent{ID: "a1", Type: "explore", Task: "look", Summary: "done", Status: completed, TranscriptPath: "/t.txt", LoopCount: 1},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("event = %+v, subagent = %+v, want %+v", got, got.Subagent, want)
	}
}
