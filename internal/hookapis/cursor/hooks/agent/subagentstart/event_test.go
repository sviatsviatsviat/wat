package subagentstart

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const (
	defaultModel = "default"
)

func TestEncode_SubagentStartAllow(t *testing.T) {
	out := cursor.AllowPermission()
	body, code, err := out.Encode()
	const want = `{"permission":"allow"}`
	if err != nil || code != 0 || string(body) != want {
		t.Fatalf("Encode() = (%q, %d, %v), want (%q, 0, nil)", body, code, err, want)
	}
}

func TestDecode_SubagentStart(t *testing.T) {
	ev := hooktest.Decode[Event](t, Event{}.Target(), `{"hook_event_name":"subagentStart","conversation_id":"c1","subagent_id":"sa1","subagent_type":"explore","task":"find files","parent_conversation_id":"c0","tool_call_id":"tc1","subagent_model":"claude-4.5-sonnet","is_parallel_worker":true,"git_branch":"main"}`)

	if ev.SubagentID != "sa1" {
		t.Errorf("SubagentID = %q, want sa1", ev.SubagentID)
	}
	if ev.SubagentType != "explore" {
		t.Errorf("SubagentType = %q, want explore", ev.SubagentType)
	}
	if ev.Task != "find files" {
		t.Errorf("Task = %q, want %q", ev.Task, "find files")
	}
}

func TestEncode_SubagentStartDeny_userMessageExitZero(t *testing.T) {
	hooktest.AssertEncoded(t, cursor.DenyPermissionWithUserMessage("pinned model blocked"),
		`{"permission":"deny","user_message":"pinned model blocked"}`, 0)
}

func TestDecode_SubagentStart_liveDefaultSentinel(t *testing.T) {
	ev := hooktest.Decode[Event](t, Event{}.Target(), `{
		"hook_event_name":"subagentStart",
		"conversation_id":"c1",
		"model":"default",
		"subagent_id":"sa2",
		"subagent_type":"general-purpose",
		"task":"find files",
		"parent_conversation_id":"c0",
		"tool_call_id":"tc2",
		"subagent_model":"default",
		"is_parallel_worker":false,
		"git_branch":"main"
	}`)
	if ev.SubagentType != "general-purpose" {
		t.Fatalf("SubagentType = %q, want general-purpose", ev.SubagentType)
	}
	// Live payload keeps wire casing; authors normalize for matchers.
	if ev.Model != defaultModel {
		t.Fatalf("Model = %q, want default", ev.Model)
	}
}
