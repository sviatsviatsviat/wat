package taskcreated

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
)

func TestDecode_TaskCreated(t *testing.T) {
	ev := mustDecode[Event](t, `{
		"session_id":"s",
		"hook_event_name":"TaskCreated",
		"task_id":"task-001",
		"task_subject":"Implement user authentication",
		"task_description":"Add login and signup endpoints",
		"teammate_name":"implementer",
		"team_name":"session-a1b2c3d4"
	}`, hookEventName)
	if ev.TaskID != "task-001" {
		t.Fatalf("TaskID = %q", ev.TaskID)
	}
	if ev.TaskSubject != "Implement user authentication" {
		t.Fatalf("TaskSubject = %q", ev.TaskSubject)
	}
	if ev.TaskDescription != "Add login and signup endpoints" {
		t.Fatalf("TaskDescription = %q", ev.TaskDescription)
	}
	if ev.TeammateName != "implementer" {
		t.Fatalf("TeammateName = %q", ev.TeammateName)
	}
	if ev.TeamName != "session-a1b2c3d4" {
		t.Fatalf("TeamName = %q", ev.TeamName)
	}
}

func TestEncode_TaskCreatedBlock(t *testing.T) {
	out, code, err := Block("rollback task").Encode()
	if err != nil {
		t.Fatal(err)
	}
	if code != event.BlockExit {
		t.Fatalf("exit = %d, want %d", code, event.BlockExit)
	}
	if string(out) != "rollback task" {
		t.Fatalf("body = %q", out)
	}
}

func TestEncode_Context(t *testing.T) {
	out := Context("more guidance")
	body, code, err := out.Encode()
	const want = `{"hookSpecificOutput":{"additionalContext":"more guidance","hookEventName":"TaskCreated"}}`
	if err != nil || code != event.SuccessExit || string(body) != want {
		t.Fatalf("Encode() = (%q, %d, %v), want (%q, %d, nil)", body, code, err, want, event.SuccessExit)
	}
	if out.Stop() {
		t.Fatal("context should allow later hooks to run")
	}
}

func mustDecode[E any](t *testing.T, raw, wantName string) E {
	t.Helper()
	ev, err := Target().Decode([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if ev.EventName() != wantName {
		t.Fatalf("EventName() = %q, want %q", ev.EventName(), wantName)
	}
	typed, ok := ev.(E)
	if !ok {
		t.Fatalf("want %T, got %T", *new(E), ev)
	}
	return typed
}
