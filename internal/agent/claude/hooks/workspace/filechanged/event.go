package filechanged

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "FileChanged"

// Event is the FileChanged hook event.
type Event struct {
	hookkit.EventMetadata[claudeFileChangedEvent] `json:"-"`
	event.Envelope
	// FilePath is the absolute path of the changed file.
	FilePath string `json:"file_path"`
	// Change is what happened to the file ("change", "add", or "unlink").
	Change string `json:"event"`
}

// Target returns the Claude Code FileChanged hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return claudeFileChangedEvent{}.Target() }

type claudeFileChangedEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeFileChangedEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}
