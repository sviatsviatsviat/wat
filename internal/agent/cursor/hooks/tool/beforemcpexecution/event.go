package beforemcpexecution

import (
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Event is the beforeMCPExecution hook event. Cursor calls it before an MCP
// tool runs so authors can allow, deny, or ask. The wire payload includes
// tool_name and tool_input plus either url (remote MCP server) or command
// (stdio MCP server).
//
// Cursor's default hook failure policy is fail-open. For security-critical
// MCP gates, set failClosed: true on the hooks.json handler so crash, timeout,
// or invalid JSON blocks the tool instead of allowing it. This event is
// deferred / not available for cloud agents per Cursor Hooks docs.
type Event struct {
	event.Envelope
	event.ToolFields
	// URL is the remote MCP server URL when present on the wire.
	URL string `json:"url"`
	// Command is the stdio MCP server command when present on the wire.
	Command string `json:"command"`
}

// EventName returns the canonical hook event name.
func (Event) EventName() string { return event.BeforeMCPExecution }

// Target returns the Cursor beforeMCPExecution hook target: its agent, its native
// event name and the decoder of its payload.
func Target() hookkit.Target {
	return hookkit.Target{Agent: runtime.Dialect, Event: event.BeforeMCPExecution, Decode: decode}
}

// Target returns the package-level Target, which lets the generic Hook name the
// event it handles.
func (Event) Target() hookkit.Target { return Target() }

func decode(raw []byte) (hookkit.Event, error) {
	return hookkit.DecodeEventErr(runtime.Codec, raw, func(e *Event, raw []byte) error {
		return e.BindToolInput(raw)
	})
}

// register registers this hook event decoder on c.
func register(c *hookkit.Codec) {
	c.Register(event.BeforeMCPExecution, decode)
}
