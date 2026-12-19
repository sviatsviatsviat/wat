package common_test

import (
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/adapters/common"
	agentcommon "github.com/sviatsviatsviat/wat/internal/agents/common"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
)

func TestToolEvent(t *testing.T) {
	env := portable.Envelope{Agent: "omega", Name: "native", Session: "s1"}
	call := &portable.ToolCall{Name: portable.ToolBash}

	pre := common.ToolEvent[portable.PreToolEvent](env, call)
	post := common.ToolEvent[portable.PostToolEvent](env, call)

	if want := (&portable.PreToolEvent{Envelope: env, Tool: call}); !reflect.DeepEqual(pre, want) {
		t.Errorf("pre event = %+v, want %+v", pre, want)
	}
	if want := (&portable.PostToolEvent{Envelope: env, Tool: call}); !reflect.DeepEqual(post, want) {
		t.Errorf("post event = %+v, want %+v", post, want)
	}
}

func TestToolCall(t *testing.T) {
	fields := agentcommon.ToolFields[agentcommon.Input, *agentcommon.Input]{ToolName: "Bash", ToolUseID: "t1"}
	if err := fields.BindToolInput([]byte(`{"tool_input":{"command":"ls"}}`)); err != nil {
		t.Fatal(err)
	}

	got := common.ToolCall(fields)

	if got.Name != portable.ToolBash || got.Native != "Bash" || got.ID != "t1" || got.Shell != "ls" {
		t.Fatalf("ToolCall = %+v", got)
	}
}
