package subagentstart

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const (
	defaultModel = "default"
)

func TestEncode_Noop(t *testing.T) {
	hooktest.AssertNoop(t, cursor.NoopPermission())
}

func TestEncode_SubagentStartAllow(t *testing.T) {
	out := cursor.AllowPermission()
	body, code, err := out.Encode()
	const want = `{"permission":"allow"}`
	if err != nil || code != 0 || string(body) != want {
		t.Fatalf("Encode() = (%q, %d, %v), want (%q, 0, nil)", body, code, err, want)
	}
}

func TestDecode_SubagentStart(t *testing.T) {
	ev := hooktest.Decode[Event](t, Target(), `{"hook_event_name":"subagentStart","conversation_id":"c1","subagent_id":"sa1","subagent_type":"explore","task":"find files","parent_conversation_id":"c0","tool_call_id":"tc1","subagent_model":"claude-4.5-sonnet","is_parallel_worker":true,"git_branch":"main"}`)

	if ev.SubagentID != "sa1" {
		t.Errorf("SubagentID = %q, want sa1", ev.SubagentID)
	}
	if ev.SubagentType != "explore" {
		t.Errorf("SubagentType = %q, want explore", ev.SubagentType)
	}
	if ev.Task != "find files" {
		t.Errorf("Task = %q, want %q", ev.Task, "find files")
	}
	if ev.ParentConversationID != "c0" {
		t.Errorf("ParentConversationID = %q, want c0", ev.ParentConversationID)
	}
	if ev.ToolCallID != "tc1" {
		t.Errorf("ToolCallID = %q, want tc1", ev.ToolCallID)
	}
	if ev.SubagentModel != "claude-4.5-sonnet" {
		t.Errorf("SubagentModel = %q, want claude-4.5-sonnet", ev.SubagentModel)
	}
	if !ev.IsParallelWorker {
		t.Error("IsParallelWorker = false, want true")
	}
	if ev.GitBranch != "main" {
		t.Errorf("GitBranch = %q, want main", ev.GitBranch)
	}
}

func TestEncode_SubagentStartDeny_userMessageExitZero(t *testing.T) {
	hooktest.AssertEncoded(t, cursor.DenyPermissionWithUserMessage("pinned model blocked"),
		`{"permission":"deny","user_message":"pinned model blocked"}`, 0)
}

func TestDecode_SubagentStart_liveDefaultSentinel(t *testing.T) {
	ev := hooktest.Decode[Event](t, Target(), `{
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
	if ev.SubagentModel != defaultModel {
		t.Fatalf("SubagentModel = %q, want default", ev.SubagentModel)
	}
	// Live payload keeps wire casing; authors normalize for matchers.
	if ev.Model != defaultModel {
		t.Fatalf("Model = %q, want default", ev.Model)
	}
}

func TestDecode_SubagentStart_liveSamePinned(t *testing.T) {
	ev := hooktest.Decode[Event](t, Target(), `{
		"hook_event_name":"subagentStart",
		"conversation_id":"c1",
		"model":"composer-2.5-fast",
		"subagent_id":"sa3",
		"subagent_type":"general-purpose",
		"task":"pinned probe",
		"parent_conversation_id":"c0",
		"tool_call_id":"tc3",
		"subagent_model":"composer-2.5-fast",
		"is_parallel_worker":false,
		"git_branch":"main"
	}`)
	if ev.Model != ev.SubagentModel {
		t.Fatalf("model=%q subagent_model=%q, want equal concrete pin", ev.Model, ev.SubagentModel)
	}
	if ev.SubagentModel == "" || ev.SubagentModel == "auto" || ev.SubagentModel == defaultModel || ev.SubagentModel == "inherit" {
		t.Fatalf("same-pinned concrete ID must not look like a sentinel: %q", ev.SubagentModel)
	}
}
