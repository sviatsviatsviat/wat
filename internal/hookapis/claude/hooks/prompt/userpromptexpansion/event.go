package userpromptexpansion

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "UserPromptExpansion"

// Event is the UserPromptExpansion hook event.
type Event struct {
	common.EventMetadata[claudeUserPromptExpansionEvent] `json:"-"`
	event.Envelope
	// ExpansionType is the expansion kind (slash_command, mcp_prompt).
	ExpansionType string `json:"expansion_type"`
	// CommandName is the slash command name.
	CommandName string `json:"command_name"`
	// CommandArgs is the slash command arguments.
	CommandArgs string `json:"command_args"`
	// CommandSource is the command source.
	CommandSource string `json:"command_source"`
	// Prompt is the expanded prompt text.
	Prompt string `json:"prompt"`
}

// Target returns the Claude Code UserPromptExpansion hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudeUserPromptExpansionEvent{}.Target() }

type claudeUserPromptExpansionEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeUserPromptExpansionEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
