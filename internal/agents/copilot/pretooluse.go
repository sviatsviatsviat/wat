package copilot

import "github.com/sviatsviatsviat/wat/internal/agents/common"

// PreToolUseEvent is the PreToolUse hook event.
type PreToolUseEvent struct {
	Envelope
	ToolFields
}

// PreToolUse is the PreToolUse event, whose hooks return an ask verdict with an
// agent-facing reason. Under Copilot cloud agent, "ask" is treated as "deny"
// because no user is available.
var PreToolUse = common.NewReasonEvent[PreToolUseEvent](Dialect, "PreToolUse")

// PreToolUseOutput is the response of a PreToolUse hook, built by
// PreToolUse.Output.
type PreToolUseOutput = common.ReasonOutput[PreToolUseEvent]

func encodeToolPermission(o *PreToolUseOutput) ([]byte, int, error) {
	out := map[string]any{"permission_decision": "ask"}
	if o.Reason() != "" {
		out["permission_decision_reason"] = o.Reason()
	}
	return common.EncodeObject(out)
}
