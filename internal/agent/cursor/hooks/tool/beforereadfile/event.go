package beforereadfile

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "beforeReadFile"

// Event is the beforeReadFile hook event.
type Event struct {
	hookkit.EventMetadata[cursorBeforeReadFileEvent] `json:"-"`
	event.Envelope
	// FilePath is the file path being read.
	FilePath string `json:"file_path"`
	// Content is the file content.
	Content string `json:"content"`
	// Attachments are additional file attachments.
	Attachments []event.Attachment `json:"attachments"`
}

// Target returns the Cursor beforeReadFile hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return cursorBeforeReadFileEvent{}.Target() }

type cursorBeforeReadFileEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorBeforeReadFileEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}
