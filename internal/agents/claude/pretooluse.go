package claude

import "github.com/sviatsviatsviat/wat/internal/agents/common"

// PreToolUseEvent is the PreToolUse hook event.
type PreToolUseEvent struct {
	Envelope
	ToolFields
}

// PreToolUse is the PreToolUse event, whose hooks return an ask verdict with an
// agent-facing reason.
var PreToolUse = common.NewReasonEvent[PreToolUseEvent](Dialect, "PreToolUse")

// PreToolUseOutput is the response of a PreToolUse hook, built by
// PreToolUse.Output.
type PreToolUseOutput = common.ReasonOutput[PreToolUseEvent]

func encodeAsk(o *PreToolUseOutput) ([]byte, int, error) {
	return marshalHookOutput(PreToolUse.Target().Event, func(_, hso map[string]any) {
		hso["permissionDecision"] = "ask"
		if o.Reason() != "" {
			hso["permissionDecisionReason"] = o.Reason()
		}
	})
}
