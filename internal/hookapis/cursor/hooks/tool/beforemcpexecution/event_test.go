package beforemcpexecution

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

func TestEncode_Noop(t *testing.T) {
	hooktest.AssertNoop(t, cursor.NoopPermission())
}

func TestDecode_BeforeMCPExecution_URLAndCommand(t *testing.T) {
	for _, tt := range decodeBeforeMCPExecutionURLAndCommandCases {
		t.Run(tt.name, func(t *testing.T) {
			e := hooktest.Decode[Event](t, Target(), tt.raw)
			if e.URL != tt.wantURL {
				t.Fatalf("URL = %q, want %q", e.URL, tt.wantURL)
			}
			if e.Command != tt.wantCommand {
				t.Fatalf("Command = %q, want %q", e.Command, tt.wantCommand)
			}
			if e.ToolName != tt.wantTool {
				t.Fatalf("ToolName = %q, want %q", e.ToolName, tt.wantTool)
			}
			if e.ModelID != tt.wantModelID {
				t.Fatalf("ModelID = %q, want %q", e.ModelID, tt.wantModelID)
			}
			if !e.ToolInput.HasRaw() {
				t.Fatal("ToolInput missing raw payload")
			}
		})
	}
}

type decodeBeforeMCPExecutionURLAndCommandCase struct {
	name        string
	raw         string
	wantURL     string
	wantCommand string
	wantTool    string
	wantModelID string
}

var decodeBeforeMCPExecutionURLAndCommandCases = []decodeBeforeMCPExecutionURLAndCommandCase{
	{
		name: "url_remote_server",
		raw: `{
				"hook_event_name":"beforeMCPExecution",
				"conversation_id":"c1",
				"generation_id":"g1",
				"model":"gpt-5",
				"model_id":"gpt-5-high",
				"model_params":[{"id":"effort","value":"high"}],
				"cursor_version":"1.7.2",
				"workspace_roots":["/w"],
				"cwd":"/w",
				"tool_name":"MCP:browser_navigate",
				"tool_input":"{\"url\":\"https://example.com\"}",
				"url":"https://mcp.example/mcp"
			}`,
		wantURL:     "https://mcp.example/mcp",
		wantCommand: "",
		wantTool:    "MCP:browser_navigate",
		wantModelID: "gpt-5-high",
	},
	{
		name: "command_stdio_server",
		raw: `{
				"hook_event_name":"beforeMCPExecution",
				"conversation_id":"c1",
				"generation_id":"g1",
				"model":"gpt-5",
				"model_id":"gpt-5-high",
				"cursor_version":"1.7.2",
				"workspace_roots":["/w"],
				"cwd":"/w",
				"tool_name":"MCP:list_resources",
				"tool_input":"{}",
				"command":"npx @example/mcp-server"
			}`,
		wantURL:     "",
		wantCommand: "npx @example/mcp-server",
		wantTool:    "MCP:list_resources",
		wantModelID: "gpt-5-high",
	},
}

func TestEncode_BeforeMCPExecutionDeny(t *testing.T) {
	out := hooktest.Encode(t, cursor.DenyPermission("mcp blocked"), event.PermissionDenyExit)
	got := hooktest.Object(t, out)
	if got["permission"] != "deny" || got["agent_message"] != "mcp blocked" {
		t.Fatalf("bad output: %s", out)
	}
}

func TestEncode_BeforeMCPAsk_enforcedPermission(t *testing.T) {
	out := hooktest.Encode(t, cursor.AskPermission("confirm MCP tool"), 0)
	got := hooktest.Object(t, out)
	if got["permission"] != "ask" {
		t.Fatalf("permission = %v, want ask (enforced on beforeMCPExecution)", got["permission"])
	}
	if got["agent_message"] != "confirm MCP tool" {
		t.Fatalf("agent_message = %v, want confirm MCP tool", got["agent_message"])
	}
	if _, ok := got["user_message"]; ok {
		t.Fatalf("Ask default must not set user_message: %s", out)
	}
}
