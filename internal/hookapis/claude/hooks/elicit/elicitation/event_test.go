package elicitation

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

func TestDecode_Elicitation(t *testing.T) {
	ev := hooktest.Decode[Event](t, Target(), `{
		"session_id":"s",
		"hook_event_name":"Elicitation",
		"mcp_server_name":"my-mcp-server",
		"message":"Please provide your credentials",
		"mode":"form",
		"elicitation_id":"elicit-123",
		"requested_schema":{"type":"object","properties":{"username":{"type":"string"}}}
	}`)
	if ev.MCPServerName != "my-mcp-server" {
		t.Fatalf("MCPServerName = %q", ev.MCPServerName)
	}
	if ev.Message != "Please provide your credentials" {
		t.Fatalf("Message = %q", ev.Message)
	}
	if ev.Mode != "form" {
		t.Fatalf("Mode = %q", ev.Mode)
	}
	if ev.ElicitationID != "elicit-123" {
		t.Fatalf("ElicitationID = %q", ev.ElicitationID)
	}
	if len(ev.RequestedSchema) == 0 {
		t.Fatal("RequestedSchema is empty")
	}

	urlEv := hooktest.Decode[Event](t, Target(), `{
		"session_id":"s",
		"hook_event_name":"Elicitation",
		"mcp_server_name":"my-mcp-server",
		"message":"Please authenticate",
		"mode":"url",
		"url":"https://auth.example.com/login"
	}`)
	if urlEv.Mode != "url" {
		t.Fatalf("Mode = %q", urlEv.Mode)
	}
	if urlEv.URL != "https://auth.example.com/login" {
		t.Fatalf("URL = %q", urlEv.URL)
	}

	got := hooktest.EncodedObject(t, Accept().WithContent(map[string]any{"answer": "yes"}), event.SuccessExit)
	hso := hooktest.FieldObject(t, got, "hookSpecificOutput")
	if hso["hookEventName"] != hookEventName {
		t.Fatalf("hookEventName = %v, want %q", hso["hookEventName"], hookEventName)
	}
	if hso["action"] != "accept" {
		t.Fatalf("action = %v", hso["action"])
	}
	content, ok := hso["content"].(map[string]any)
	if !ok || content["answer"] != "yes" {
		t.Fatalf("content = %v", hso["content"])
	}

	// The package has no Noop builder; empty output is the zero-state contract.
	if !event.ElicitationAction[Event]("", false).IsZero() {
		t.Fatal("empty elicitation output should be zero")
	}
}
