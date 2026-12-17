package pretool

import (
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

// Run handles one Event of the portable pretool event. A nil Result means the
// hook has no opinion and a non-nil error means it failed.
type Run = model.Run[Event, Result]

// NewHook returns the portable PreTool hook that runs run. A nil run fails when
// the hook is invoked.
func NewHook(run Run) hooks.Hook { return hooks.NewHook(Target(), run) }
