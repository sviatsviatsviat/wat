package beforemcpexecution

import "testing"

func TestDecode(t *testing.T) {
	target := Event{}.Target()
	if target.Agent != "cursor" || target.Event != "beforeMCPExecution" {
		t.Fatalf("Target = %s/%s, want cursor/beforeMCPExecution", target.Agent, target.Event)
	}
	tests := []struct{ name, raw, tool string }{
		{"a remote server", `{"hook_event_name":"beforeMCPExecution","conversation_id":"c1","tool_name":"MCP:browser_navigate","tool_input":"{\"url\":\"https://example.com\"}","url":"https://mcp.example/mcp"}`, "MCP:browser_navigate"},
		{"a stdio server", `{"hook_event_name":"beforeMCPExecution","conversation_id":"c1","tool_name":"MCP:list_resources","tool_input":"{}","command":"npx server"}`, "MCP:list_resources"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decoded, err := target.Decode([]byte(tt.raw))
			if err != nil {
				t.Fatal(err)
			}
			ev, ok := decoded.(Event)
			if !ok || ev.ConversationID != "c1" || ev.ToolName != tt.tool || !ev.ToolInput.HasRaw() {
				t.Fatalf("Decode = %#v", decoded)
			}
		})
	}
}
