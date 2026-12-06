package beforetabfileread

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

const hookEventName = "beforeTabFileRead"

// Event is the beforeTabFileRead hook event.
//
// Tab (inline completions) only; Cursor does not run this hook in cloud agents.
// Input is file_path and content (no attachments). Output is permission
// allow|deny only; see [Allow] and [Deny].
type Event struct {
	common.EventMetadata[cursorBeforeTabFileReadEvent] `json:"-"`
	event.Envelope
	// FilePath is the file path being read.
	FilePath string `json:"file_path"`
	// Content is the file content.
	Content string `json:"content"`
}

// Target returns the Cursor beforeTabFileRead hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return cursorBeforeTabFileReadEvent{}.Target() }

type cursorBeforeTabFileReadEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorBeforeTabFileReadEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
