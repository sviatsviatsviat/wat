package beforereadfile

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecode_BeforeReadFile(t *testing.T) {
	hooktest.Decode[Event](t, Event{}.Target(), `{"hook_event_name":"beforeReadFile","conversation_id":"c1","file_path":"a.go","content":"package main"}`)
}

func TestEncode_BeforeReadFileDeny_userMessageExitZero(t *testing.T) {
	hooktest.AssertEncoded(t, event.DenyPermissionUserMessage("sensitive file blocked"),
		`{"permission":"deny","user_message":"sensitive file blocked"}`, 0)
}
