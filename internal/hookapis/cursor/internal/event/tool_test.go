package event

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestToolFields_BindToolInput(t *testing.T) {
	tf := hooktest.BindToolFixture[ToolFields](t, `{"tool_name":"Shell","tool_input":{"command":"echo hi"},"tool_use_id":"tu-1"}`)
	if tf.ToolName != "Shell" || tf.ToolUseID != "tu-1" {
		t.Fatalf("tool = %q with use ID %q, want Shell and tu-1", tf.ToolName, tf.ToolUseID)
	}
	hooktest.AssertToolPayload(t, tf.ToolInput.Input, "Shell", `{"command":"echo hi"}`)
}
