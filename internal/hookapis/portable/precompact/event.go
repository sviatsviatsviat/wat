package precompact

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

// Event is the normalized view of context compaction about to run, as every agent that reports it
// supplies it.
type Event struct {
	model.Envelope
	Compact *model.CompactInfo
}

// FromCompact builds a portable event from the envelope and native compaction details.
func FromCompact(env model.Envelope, info model.CompactInfo) *Event {
	return &Event{Envelope: env, Compact: &info}
}

// Run handles one Event of the portable precompact event, which no agent answers. A
// non-nil error means the hook failed.
type Run = func(ctx context.Context, env common.Env, e Event) error

// Hook is the module hook of the portable PreCompact event. A module lists it in
// Module.Hooks and wat resolves it, with the manifest of each agent, to the
// native hooks of every agent that supports the event, so the Hook has no
// Targets of its own and its Invoke fails. A nil Run makes the resolved hooks
// fail when invoked.
type Hook struct {
	adapt.Unresolved
	// Run handles the normalized event. A nil Run fails when a resolved hook is invoked.
	Run Run
}
