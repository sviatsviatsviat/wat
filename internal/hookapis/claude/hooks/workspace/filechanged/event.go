package filechanged

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "FileChanged"

// Event is the FileChanged hook event.
type Event struct {
	common.EventMetadata[claudeFileChangedEvent] `json:"-"`
	event.Envelope
	// FilePath is the absolute path of the changed file.
	FilePath string `json:"file_path"`
	// Change is what happened to the file ("change", "add", or "unlink").
	Change string `json:"event"`
}

// Target returns the Claude Code FileChanged hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudeFileChangedEvent{}.Target() }
