package userprompt

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

// Event is the normalized view of the user submitting a prompt, as every agent that reports it
// supplies it.
type Event struct {
	model.Envelope
	Prompt string
}

// FromPrompt joins the normalized envelope and the user's prompt, which may
// be empty.
func FromPrompt(env model.Envelope, prompt string) *Event {
	return &Event{Envelope: env, Prompt: prompt}
}

// Run handles one Event of the portable userprompt event, which no agent answers. A
// non-nil error means the hook failed.
type Run = func(ctx context.Context, env common.Env, e Event) error

// Hook is the module hook of the portable UserPrompt event. A module lists it in
// Module.Hooks and wat resolves it, with the manifest of each agent, to the
// native hooks of every agent that supports the event, so the Hook has no
// Targets of its own and its Invoke fails. A nil Run makes the resolved hooks
// fail when invoked.
type Hook struct {
	adapt.Unresolved
	// Run handles the normalized event. A nil Run fails when a resolved hook is invoked.
	Run Run
}
