package hooks_test

import (
	"fmt"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/taskcompleted"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/agent/taskcreated"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/elicit/elicitation"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/elicit/elicitationresult"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/workspace/cwdchanged"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/workspace/filechanged"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const (
	elicitationEvent       = "Elicitation"
	elicitationResultEvent = "ElicitationResult"
)

func TestWatchOutputs(t *testing.T) {
	tests := []struct {
		event string
		path  string
		set   func([]string) common.Output
		chain func([]string) common.Output
		noop  common.Output
	}{
		{
			event: "CwdChanged", path: "/a/.envrc",
			set:   func(paths []string) common.Output { return cwdchanged.WatchPaths(paths) },
			chain: func(paths []string) common.Output { return cwdchanged.Noop().WithWatchPaths(paths) },
			noop:  cwdchanged.Noop(),
		},
		{
			event: "FileChanged", path: "/w/.env",
			set:   func(paths []string) common.Output { return filechanged.WatchPaths(paths) },
			chain: func(paths []string) common.Output { return filechanged.Noop().WithWatchPaths(paths) },
			noop:  filechanged.Noop(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.event, func(t *testing.T) {
			prefix := `{"hookSpecificOutput":{"hookEventName":"` + tt.event + `","watchPaths":`
			hooktest.AssertEncoded(t, tt.set([]string{tt.path}), prefix+`["`+tt.path+`"]}}`, 0)
			hooktest.AssertEncoded(t, tt.set(nil), prefix+`[]}}`, 0)
			hooktest.AssertEncoded(t, tt.set([]string{}), prefix+`[]}}`, 0)
			chained := tt.chain([]string{tt.path})
			hooktest.AssertEncoded(t, chained, prefix+`["`+tt.path+`"]}}`, 0)
			hooktest.AssertState(t, chained, false, false)
			hooktest.AssertEncoded(t, tt.noop, "", 0)
			hooktest.AssertState(t, tt.noop, true, false)
		})
	}
}

func TestElicitationActions(t *testing.T) {
	tests := []struct {
		event  string
		action string
		out    common.Output
		stop   bool
	}{
		{elicitationEvent, "accept", elicitation.Accept(), false},
		{elicitationEvent, "decline", elicitation.Decline(), true},
		{elicitationEvent, "cancel", elicitation.Cancel(), true},
		{elicitationResultEvent, "accept", elicitationresult.Accept(), false},
		{elicitationResultEvent, "decline", elicitationresult.Decline(), true},
		{elicitationResultEvent, "cancel", elicitationresult.Cancel(), true},
	}
	for _, tt := range tests {
		t.Run(tt.event+"/"+tt.action, func(t *testing.T) {
			want := `{"hookSpecificOutput":{"action":"` + tt.action + `","hookEventName":"` + tt.event + `"}}`
			hooktest.AssertEncoded(t, tt.out, want, 0)
			hooktest.AssertState(t, tt.out, false, tt.stop)
		})
	}
}

func TestTaskPayloads(t *testing.T) {
	const payload = `{
		"session_id":"s",
		"hook_event_name":%q,
		"task_id":"task-001",
		"task_subject":"Implement user authentication",
		"task_description":"Add login and signup endpoints",
		"teammate_name":"implementer",
		"team_name":"session-a1b2c3d4"
	}`
	want := event.TaskFields{
		TaskID: "task-001", TaskSubject: "Implement user authentication",
		TaskDescription: "Add login and signup endpoints", TeammateName: "implementer", TeamName: "session-a1b2c3d4",
	}
	t.Run("created", func(t *testing.T) {
		e := hooktest.Decode[taskcreated.Event](t, taskcreated.Target(), fmt.Sprintf(payload, "TaskCreated"))
		if e.TaskFields != want {
			t.Fatalf("task fields = %+v, want %+v", e.TaskFields, want)
		}
	})
	t.Run("completed", func(t *testing.T) {
		e := hooktest.Decode[taskcompleted.Event](t, taskcompleted.Target(), fmt.Sprintf(payload, "TaskCompleted"))
		if e.TaskFields != want {
			t.Fatalf("task fields = %+v, want %+v", e.TaskFields, want)
		}
	})
}
