package beforereadfile

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

const hookEventName = "beforeReadFile"

// Event is the beforeReadFile hook event.
type Event struct {
	common.EventMetadata[cursorBeforeReadFileEvent] `json:"-"`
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
func Target() common.Target { return cursorBeforeReadFileEvent{}.Target() }
