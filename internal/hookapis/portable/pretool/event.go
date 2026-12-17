package pretool

import (
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

// Event is the normalized view of a tool call about to run, as every agent
// that reports it supplies it. Not every agent supplies every detail, so
// nil-check Tool.
type Event struct {
	model.Envelope
	Tool *model.ToolCall
}

// Target returns the portable target of Event, which no agent sends.
func Target() hooks.Target {
	return hooks.Target{Agent: model.Dialect, Event: "PreTool"}
}
