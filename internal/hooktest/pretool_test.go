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
		hooktest.AssertResultHook[claudepre.Event, claudepre.Output](t, claudepre.Target(), `{"hook_event_name":"PreToolUse","session_id":"s1","tool_name":"Bash","tool_input":{"command":"ls"}}`, claudepre.Deny("no"))
	})
	t.Run("copilot", func(t *testing.T) {
		hooktest.AssertResultHook[copilotpre.Event, copilotpre.Output](t, copilotpre.Target(), `{"hook_event_name":"PreToolUse","session_id":"s1","tool_name":"Bash","tool_input":{"command":"ls"}}`, copilotpre.Deny("no"))
	})
	t.Run("cursor", func(t *testing.T) {
		hooktest.AssertResultHook[cursorpre.Event, cursorpre.Output](t, cursorpre.Target(), `{"hook_event_name":"preToolUse","tool_name":"Shell","tool_input":{"command":"ls"}}`, cursor.DenyPermission("no"))
	})
}

func TestPreToolOutputs(t *testing.T) {
	tests := []struct {
		name string
		out  common.Output
		body string
		exit int
	}{
		{"claude/Allow", claudepre.Allow(), `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"allow"}}`, 0},
		{"claude/Deny", claudepre.Deny("no"), `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"no"}}`, 0},
		{"claude/Ask", claudepre.Ask("sure?"), `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"sure?"}}`, 0},
		{"claude/Defer", claudepre.Defer(), `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"defer"}}`, 0},
		{"copilot/Allow", copilotpre.Allow(), `{"permission_decision":"allow"}`, 0},
		{"copilot/Deny", copilotpre.Deny("no"), `{"permission_decision":"deny","permission_decision_reason":"no"}`, 0},
		{"copilot/Ask", copilotpre.Ask("sure?"), `{"permission_decision":"ask","permission_decision_reason":"sure?"}`, 0},
		{"cursor/Allow", cursor.AllowPermission(), `{"permission":"allow"}`, 0},
		{"cursor/Deny", cursor.DenyPermission("no"), `{"agent_message":"no","permission":"deny"}`, 2},
		{"cursor/Ask", cursor.AskPermission("sure?"), `{"agent_message":"sure?","permission":"ask"}`, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hooktest.AssertEncoded(t, tt.out, tt.body, tt.exit)
		})
	}
}
