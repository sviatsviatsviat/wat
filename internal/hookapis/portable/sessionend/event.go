package sessionend

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

// Event is the normalized view of a session ending, as every agent that reports it
// supplies it.
type Event struct {
	model.Envelope
	Life *model.Lifecycle
}

// NativeHook binds the event envelope, reason, and background mapping to a
// portable session-end handler.
func NativeHook[N common.TargetEvent](details func(N) (model.Envelope, string, bool)) func(Run) common.Hook {
	return adapt.Observing(func(native N) *Event {
		env, reason, background := details(native)
		return &Event{Envelope: env, Life: &model.Lifecycle{Reason: reason, Background: background}}
	})
}

// Run handles one Event of the portable sessionend event, which no agent answers. A
// non-nil error means the hook failed.
type Run = func(ctx context.Context, env common.Env, e Event) error

// Hook is the module hook of the portable SessionEnd event. A module lists it in
// Module.Hooks and wat resolves it, with the manifest of each agent, to the
// native hooks of every agent that supports the event, so the Hook has no
// Targets of its own and its Invoke fails. A nil Run makes the resolved hooks
// fail when invoked.
type Hook struct {
	adapt.Unresolved
	// Run handles the normalized event. A nil Run fails when a resolved hook is invoked.
	Run Run
}
