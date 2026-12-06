package posttoolbatch

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/tools"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "PostToolBatch"

// Call is one tool invocation entry in a PostToolBatch event.
type Call struct {
	event.ToolFields
	// ToolResponse is the tool response JSON (string or content-block array).
	ToolResponse json.RawMessage `json:"tool_response"`
}

// Event is the PostToolBatch hook event.
type Event struct {
	common.EventMetadata[claudePostToolBatchEvent] `json:"-"`
	event.Envelope
	// ToolCalls holds per-call metadata for the resolved parallel batch.
	ToolCalls []Call `json:"tool_calls"`
}

func bindToolInputs(e *Event, raw []byte) {
	var wire struct {
		ToolCalls []struct {
			ToolName  string          `json:"tool_name"`
			ToolInput json.RawMessage `json:"tool_input"`
		} `json:"tool_calls"`
	}
	_ = json.Unmarshal(raw, &wire)
	for i := range e.ToolCalls {
		var input json.RawMessage
		if i < len(wire.ToolCalls) {
			input = common.NullToNil(wire.ToolCalls[i].ToolInput)
		}
		e.ToolCalls[i].ToolInput = tools.NewInput(e.ToolCalls[i].ToolName, input)
	}
}

// Target returns the Claude Code PostToolBatch hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudePostToolBatchEvent{}.Target() }

type claudePostToolBatchEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudePostToolBatchEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, decode)
}

func decode(raw []byte) (common.Event, error) {
	return common.DecodeEvent(runtime.Codec, raw, bindToolInputs)
}
