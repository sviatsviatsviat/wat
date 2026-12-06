package beforereadfile

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestEncode_Noop(t *testing.T) {
	hooktest.AssertNoop(t, cursor.NoopPermission())
}

func TestDecode_BeforeReadFile(t *testing.T) {
	hooktest.Decode[Event](t, Target(), `{"hook_event_name":"beforeReadFile","conversation_id":"c1","file_path":"a.go","content":"package main"}`)
}

func TestEncode_BeforeReadFileDeny_userMessageExitZero(t *testing.T) {
	hooktest.AssertEncoded(t, cursor.DenyPermissionWithUserMessage("sensitive file blocked"),
		`{"permission":"deny","user_message":"sensitive file blocked"}`, 0)
}

func TestEncode_BeforeReadFileDeny_stripsChainedAgentFields(t *testing.T) {
	out := cursor.DenyPermissionWithUserMessage("sensitive").
		WithAgentMessage("agent").
		WithUpdatedInput(map[string]any{"path": "secret"})
	hooktest.AssertEncoded(t, out, `{"permission":"deny","user_message":"sensitive"}`, 0)
}
