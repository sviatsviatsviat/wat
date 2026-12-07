package event

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const bashTool = "Bash"

func TestToolFields_BindToolInput(t *testing.T) {
	tf := hooktest.BindToolFixture[ToolFields](t, `{"tool_name":"Bash","tool_input":{"command":"ls"},"tool_use_id":"tu-1"}`)
	if tf.ToolName != bashTool || tf.ToolUseID != "tu-1" {
		t.Fatalf("tool = %q with use ID %q, want Bash and tu-1", tf.ToolName, tf.ToolUseID)
	}
	hooktest.AssertToolPayload(t, tf.ToolInput.Input, bashTool, `{"command":"ls"}`)
}
