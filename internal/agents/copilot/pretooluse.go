package copilot

import (
	"github.com/sviatsviatsviat/wat/internal/agents/common"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

const preToolUseEventName = "PreToolUse"

// PreToolUseEvent is the PreToolUse hook event.
type PreToolUseEvent struct {
	Envelope
	ToolFields
}

// PreToolUseOutput is the response for PreToolUse events.
// Construct via AskPreToolUse. A nil value is a no-op.
type PreToolUseOutput struct {
	reason string
}

// PreToolUseTarget is the target of the PreToolUse hook event.
func PreToolUseTarget() hooks.Target {
	return hooks.Target{Agent: Dialect, Event: preToolUseEventName}
}

// AskPreToolUse returns an ask verdict with an agent-facing reason. Under Copilot
// cloud agent, "ask" is treated as "deny" because no user is available.
func AskPreToolUse(reason string) *PreToolUseOutput {
	return &PreToolUseOutput{reason: reason}
}

func mergeToolPermissions(acc, out *PreToolUseOutput) *PreToolUseOutput {
	return &PreToolUseOutput{reason: common.JoinReasons(acc.reason, out.reason)}
}

func encodeToolPermission(o *PreToolUseOutput) ([]byte, int, error) {
	out := map[string]any{"permission_decision": "ask"}
	if o.reason != "" {
		out["permission_decision_reason"] = o.reason
	}
	return common.EncodeObject(out)
}
