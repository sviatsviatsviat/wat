package instructionsloaded

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "InstructionsLoaded"

// Event is the InstructionsLoaded hook event.
type Event struct {
	common.EventMetadata[claudeInstructionsLoadedEvent] `json:"-"`
	event.Envelope
	// FilePath is the loaded instruction file path.
	FilePath string `json:"file_path"`
	// MemoryType is the memory type (User, Project, Local, Managed).
	MemoryType string `json:"memory_type"`
	// LoadReason is why the file was loaded.
	LoadReason string `json:"load_reason"`
	// Globs are glob patterns when applicable.
	Globs []string `json:"globs,omitempty"`
	// TriggerFilePath is the file that triggered loading.
	TriggerFilePath string `json:"trigger_file_path,omitempty"`
	// ParentFilePath is the parent file path when nested.
	ParentFilePath string `json:"parent_file_path,omitempty"`
}

// Target returns the Claude Code InstructionsLoaded hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudeInstructionsLoadedEvent{}.Target() }

type claudeInstructionsLoadedEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeInstructionsLoadedEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
