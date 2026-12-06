package posttoolbatch

import (
	"encoding/json"

	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/tools"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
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
	hookkit.EventMetadata[claudePostToolBatchEvent] `json:"-"`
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
			input = hookkit.NullToNil(wire.ToolCalls[i].ToolInput)
		}
		e.ToolCalls[i].ToolInput = tools.NewInput(e.ToolCalls[i].ToolName, input)
	}
}

// Target returns the Claude Code PostToolBatch hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudePostToolBatchEvent{}.Target() }

type claudePostToolBatchEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudePostToolBatchEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, decode)
}

func decode(raw []byte) (hookkit.Event, error) {
	return hookkit.DecodeEvent(runtime.Codec, raw, bindToolInputs)
}
