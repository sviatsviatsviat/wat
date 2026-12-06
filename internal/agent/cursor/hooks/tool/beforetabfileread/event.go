package beforetabfileread

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

const hookEventName = "beforeTabFileRead"

// Event is the beforeTabFileRead hook event.
//
// Tab (inline completions) only; Cursor does not run this hook in cloud agents.
// Input is file_path and content (no attachments). Output is permission
// allow|deny only; see [Allow] and [Deny].
type Event struct {
	hookkit.EventMetadata[cursorBeforeTabFileReadEvent] `json:"-"`
	event.Envelope
	// FilePath is the file path being read.
	FilePath string `json:"file_path"`
	// Content is the file content.
	Content string `json:"content"`
}

// Target returns the Cursor beforeTabFileRead hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target { return cursorBeforeTabFileReadEvent{}.Target() }

type cursorBeforeTabFileReadEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorBeforeTabFileReadEvent) Target() hookkit.Target {
	return runtime.Codec.Target(hookEventName, hookkit.EventDecoder[Event](runtime.Codec))
}
