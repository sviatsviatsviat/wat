package copilot

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestToolFields_BindToolInput(t *testing.T) {
	raw := []byte(`{"tool_name":"bash","tool_input":{"command":"ls"}}`)
	var got ToolFields
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	err := got.BindToolInput(raw)
	if err != nil || got.NativeToolName() != "bash" || string(got.Input().Raw()) != `{"command":"ls"}` {
		t.Fatalf("BindToolInput = %v, tool %q, input %s", err, got.NativeToolName(), got.Input().Raw())
	}
}

func TestToolFields_BindToolInput_camelCaseFields(t *testing.T) {
	raw := []byte(`{"toolName":"bash","toolArgs":{"command":"pwd"}}`)
	var got ToolFields
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if err := got.BindToolInput(raw); err == nil || !strings.Contains(err.Error(), "tool_name is required") {
		t.Fatalf("BindToolInput = %v, want an error naming tool_name", err)
	}
}
