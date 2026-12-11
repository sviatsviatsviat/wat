package dispatch

import (
	"io"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Request identifies one hook invocation.
type Request struct {
	// Root is the absolute path of the directory that contains .wat.json. Hooks
	// see it as Env.Root.
	Root string
	// Hooks are the enabled hooks in invocation order. Nil holds none.
	Hooks []common.Hook
	// Agent is the canonical agent dialect name ("claude", "copilot" or
	// "cursor") that sent the event.
	Agent string
	// Event is the native event name as the agent writes it, for example
	// "PreToolUse".
	Event string
}

// Streams holds the process streams of one invocation.
type Streams struct {
	// In carries the agent's event payload.
	In io.Reader
	// Out receives the response to the agent.
	Out io.Writer
	// Err receives diagnostics and any response the agent reads from stderr.
	Err io.Writer
}
