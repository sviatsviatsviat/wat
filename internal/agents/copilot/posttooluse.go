package copilot

import "github.com/sviatsviatsviat/wat/internal/agents/common"

// PostToolUseEvent is the PostToolUse hook event, sent after a tool call
// succeeded; a failed one sends postToolUseFailure. It reads no tool_result.
// See https://docs.github.com/en/copilot/reference/hooks-reference.
type PostToolUseEvent struct {
	Envelope
	ToolFields
}

// PostToolUse is the PostToolUse event, whose hooks give the model a message:
// Copilot appends additionalContext, capped at 10 KB, to the tool's result.
// It has no block decision.
var PostToolUse = common.NewReasonEvent[PostToolUseEvent](Dialect, "PostToolUse")

// PostToolUseOutput is the response of a PostToolUse hook, built by
// PostToolUse.Output.
type PostToolUseOutput = common.ReasonOutput[PostToolUseEvent]

func encodeAdditionalContext(o *PostToolUseOutput) ([]byte, int, error) {
	return common.EncodeStringField("additionalContext", o.Reason())
}
