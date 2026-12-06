package filechanged

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "FileChanged"

// Event is the FileChanged hook event.
type Event struct {
	event.Envelope
	// FilePath is the absolute path of the changed file.
	FilePath string `json:"file_path"`
	// Change is what happened to the file ("change", "add", or "unlink").
	Change string `json:"event"`
}

// EventName returns the hook event name.
func (Event) EventName() string { return hookEventName }

// Target returns the Claude Code FileChanged hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: hookEventName, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }
