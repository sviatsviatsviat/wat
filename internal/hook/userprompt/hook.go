package userprompt

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/hook/internal/claude"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/copilot"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/cursor"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/route"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
)

// Event is the normalized view of the user submitting a prompt, as every agent that reports it
// supplies it.
type Event = model.UserPromptEvent

// Hook is a module hook for the portable UserPrompt event: Name and Summary identify
// it in its module and Run observes each Event.
type Hook struct {
	// Name identifies the hook within its module and is the key of its
	// [hooks.<Name>] table in the module's config. It must be non-empty and
	// unique within the module.
	Name string
	// Summary is a one-line description of what the hook does.
	Summary string
	// Run handles one event. env gives access to the repository and the checks
	// of the hook's module. A non-nil error means the hook failed. Run must be
	// non-nil.
	Run func(ctx context.Context, env module.Env, e Event) error
}

var _ module.Hook = Hook{}

// routes lists the native events the portable event covers.
var routes = []route.Route[Event, route.None]{
	route.Observe[route.None](claude.MapUserPromptSubmit),
	route.Observe[route.None](copilot.MapUserPromptSubmitted),
	route.Observe[route.None](cursor.MapBeforeSubmitPrompt),
}

// HookName returns h.Name.
func (h Hook) HookName() string { return h.Name }

// HookSummary returns h.Summary.
func (h Hook) HookSummary() string { return h.Summary }

// Targets returns the native events of every agent that reports the user submitting a prompt.
func (Hook) Targets() []hookkit.Target { return route.Targets(routes) }

// Invoke maps ev, which must be an event of one of Targets decoded with that
// Target's Decode, to an Event and calls h.Run. The Output is always nil. It
// returns an error when ev has another type, h.Run is nil or h.Run fails.
func (h Hook) Invoke(ctx context.Context, env module.Env, _ hookkit.Target, ev hookkit.Event) (hookkit.Output, error) {
	return route.InvokeObserve(ctx, env, h.Name, routes, h.Run, ev)
}
