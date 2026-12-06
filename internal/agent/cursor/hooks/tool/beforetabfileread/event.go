package beforetabfileread

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the beforeTabFileRead hook event.
//
// Tab (inline completions) only; Cursor does not run this hook in cloud agents.
// Input is file_path and content (no attachments). Output is permission
// allow|deny only — see [Results].
type Event struct {
	event.Envelope
	// FilePath is the file path being read.
	FilePath string `json:"file_path"`
	// Content is the file content.
	Content string `json:"content"`
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.BeforeTabFileRead }

// Target returns the Cursor beforeTabFileRead hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.BeforeTabFileRead, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.BeforeTabFileRead, Target().Decode)
}
