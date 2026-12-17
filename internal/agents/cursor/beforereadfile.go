package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

const beforeReadFileEventName = "beforeReadFile"

// BeforeReadFileEvent is the beforeReadFile hook event.
type BeforeReadFileEvent struct {
	Envelope
}

// BeforeReadFileTarget is the target of the beforeReadFile hook event.
func BeforeReadFileTarget() hooks.Target {
	return hooks.Target{Agent: Dialect, Event: beforeReadFileEventName}
}
