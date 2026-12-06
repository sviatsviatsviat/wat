package event

import (
	"encoding/json"
	"testing"
)

func TestToolFields_BindToolInput(t *testing.T) {
	raw := []byte(`{"tool_name":"Bash","tool_input":{"command":"ls"},"tool_use_id":"tu-1"}`)
	var tf ToolFields
	if err := json.Unmarshal(raw, &tf); err != nil {
		t.Fatal(err)
	}
	if err := tf.BindToolInput(raw); err != nil {
		t.Fatal(err)
	}
	if tf.ToolName != "Bash" {
		t.Fatalf("ToolName = %q, want Bash", tf.ToolName)
	}
	if tf.ToolUseID != "tu-1" {
		t.Fatalf("ToolUseID = %q, want tu-1", tf.ToolUseID)
	}
	if string(tf.ToolInput.Raw()) != `{"command":"ls"}` {
		t.Fatalf("ToolInput.Raw() = %s", tf.ToolInput.Raw())
	}
}

func TestToolFields_BindToolInput_missingToolName(t *testing.T) {
	var tf ToolFields
	if err := tf.BindToolInput([]byte(`{}`)); err == nil {
		t.Fatal("BindToolInput returned nil for a payload without tool_name")
	}
}
