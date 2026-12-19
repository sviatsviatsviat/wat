package claude

import "github.com/sviatsviatsviat/wat/internal/agents/common"

// PostToolUseEvent is the PostToolUse hook event, sent after a tool call
// succeeded; a failed one sends PostToolUseFailure. It reads no tool_response.
// See https://code.claude.com/docs/en/hooks.md.
type PostToolUseEvent struct {
	Envelope
	ToolFields
}

// PostToolUse is the PostToolUse event, whose hooks give Claude a message: it
// reads additionalContext of hookSpecificOutput next to the tool result.
var PostToolUse = common.NewReasonEvent[PostToolUseEvent](Dialect, "PostToolUse")

// PostToolUseOutput is the response of a PostToolUse hook, built by
// PostToolUse.Output.
type PostToolUseOutput = common.ReasonOutput[PostToolUseEvent]

func encodeAdditionalContext(o *PostToolUseOutput) ([]byte, int, error) {
	return marshalHookOutput(PostToolUse.Target().Event, func(_, hso map[string]any) {
		if o.Reason() != "" {
			hso["additionalContext"] = o.Reason()
		}
	})
}
