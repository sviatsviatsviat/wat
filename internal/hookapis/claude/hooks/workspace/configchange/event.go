package configchange

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const hookEventName = "ConfigChange"

// Event is the ConfigChange hook event.
type Event struct {
	common.EventMetadata[claudeConfigChangeEvent] `json:"-"`
	event.Envelope
	// Source is the config source that changed.
	Source string `json:"source"`
	// FilePath is the path of the changed configuration file when provided.
	FilePath string `json:"file_path"`
}

// Target returns the Claude Code ConfigChange hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return claudeConfigChangeEvent{}.Target() }

type claudeConfigChangeEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudeConfigChangeEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
