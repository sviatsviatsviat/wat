package instructionsloaded

import (
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the InstructionsLoaded hook event.
type Event struct {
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

// EventName returns the hook event name.
func (Event) EventName() string { return event.InstructionsLoaded }

// Target returns the Claude Code InstructionsLoaded hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.InstructionsLoaded, Decode: hookkit.EventDecoder[Event](runtime.Codec)}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.InstructionsLoaded, Target().Decode)
}
