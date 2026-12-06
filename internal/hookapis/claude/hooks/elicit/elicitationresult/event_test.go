package elicitationresult

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecode_ElicitationResult(t *testing.T) {
	ev := hooktest.Decode[Event](t, Target(), `{
		"session_id":"s",
		"hook_event_name":"ElicitationResult",
		"mcp_server_name":"my-mcp-server",
		"action":"accept",
		"content":{"username":"alice"},
		"mode":"form",
		"elicitation_id":"elicit-123"
	}`)
	if ev.MCPServerName != "my-mcp-server" {
		t.Fatalf("MCPServerName = %q", ev.MCPServerName)
	}
	if ev.Action != "accept" {
		t.Fatalf("Action = %q", ev.Action)
	}
	if ev.Mode != "form" {
		t.Fatalf("Mode = %q", ev.Mode)
	}
	if ev.ElicitationID != "elicit-123" {
		t.Fatalf("ElicitationID = %q", ev.ElicitationID)
	}
	if string(ev.Content) != `{"username":"alice"}` {
		t.Fatalf("Content = %s", ev.Content)
	}
}
