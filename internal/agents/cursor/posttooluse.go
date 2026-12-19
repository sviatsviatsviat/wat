package cursor

import "github.com/sviatsviatsviat/wat/internal/agents/common"

// PostToolUseEvent is the postToolUse hook event, sent after a tool call
// succeeded; a failed one sends postToolUseFailure. https://cursor.com/docs/hooks
// redirects to the mirror read here: https://docs.grok.com/build/agents-window/hooks.
type PostToolUseEvent struct {
	Envelope
	ToolFields
}

// PostToolUse is the postToolUse event, whose hooks give the model a message:
// Cursor injects additional_context into the conversation after the tool
// result. afterShellExecution and afterFileEdit have no output.
var PostToolUse = common.NewReasonEvent[PostToolUseEvent](Dialect, "postToolUse")

// PostToolUseOutput is the response of a postToolUse hook, built by
// PostToolUse.Output.
type PostToolUseOutput = common.ReasonOutput[PostToolUseEvent]

func encodeAdditionalContext(o *PostToolUseOutput) ([]byte, int, error) {
	return common.EncodeStringField("additional_context", o.Reason())
}
