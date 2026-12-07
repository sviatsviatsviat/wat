package hooktest_test

import (
	"testing"

	claudepre "github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	copilotpre "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor"
	cursorpre "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestPreToolHook(t *testing.T) {
	t.Run("claude", func(t *testing.T) {
		hooktest.AssertResultHook[claudepre.Event, claudepre.Output](t, claudepre.Event{}.Target(), `{"hook_event_name":"PreToolUse","session_id":"s1","tool_name":"Bash","tool_input":{"command":"ls"}}`, claudepre.Ask("no"))
	})
	t.Run("copilot", func(t *testing.T) {
		hooktest.AssertResultHook[copilotpre.Event, copilotpre.Output](t, copilotpre.Event{}.Target(), `{"hook_event_name":"PreToolUse","session_id":"s1","tool_name":"Bash","tool_input":{"command":"ls"}}`, copilotpre.Ask("no"))
	})
	t.Run("cursor", func(t *testing.T) {
		hooktest.AssertResultHook[cursorpre.Event, cursorpre.Output](t, cursorpre.Event{}.Target(), `{"hook_event_name":"preToolUse","tool_name":"Shell","tool_input":{"command":"ls"}}`, cursor.AskPermission("no"))
	})
}

func TestPreToolOutputs(t *testing.T) {
	tests := []struct {
		name string
		out  common.Output
		body string
		exit int
	}{
		{"claude/Ask", claudepre.Ask("sure?"), `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"sure?"}}`, 0},
		{"copilot/Ask", copilotpre.Ask("sure?"), `{"permission_decision":"ask","permission_decision_reason":"sure?"}`, 0},
		{"cursor/DenyWithUserMessage", cursor.DenyPermissionWithUserMessage("no"), `{"permission":"deny","user_message":"no"}`, 0},
		{"cursor/Ask", cursor.AskPermission("sure?"), `{"agent_message":"sure?","permission":"ask"}`, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hooktest.AssertEncoded(t, tt.out, tt.body, tt.exit)
		})
	}
}
