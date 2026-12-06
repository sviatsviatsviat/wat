package cursor

import "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"

// PermissionOutput is a Cursor permission response. A nil response leaves the
// decision to Cursor.
type PermissionOutput = event.PermissionOutput

// AllowPermission permits the action without adding a message.
func AllowPermission() PermissionOutput { return event.AllowPermission() }

// DenyPermission blocks the action with an agent-facing message and exit 2.
func DenyPermission(message string) PermissionOutput { return event.DenyPermission(message) }

// AskPermission requests user approval on beforeShellExecution and
// beforeMCPExecution. preToolUse accepts the JSON value without enforcing it.
func AskPermission(message string) PermissionOutput { return event.AskPermission(message) }

// NoopPermission returns an empty permission response for callers that need
// to chain a fluent option before producing an output.
func NoopPermission() PermissionOutput { return event.NoopPermission() }

// DenyPermissionWithUserMessage blocks a beforeReadFile or subagentStart
// action with user_message in JSON and exit 0.
func DenyPermissionWithUserMessage(message string) PermissionOutput {
	return event.DenyPermissionUserMessage(message)
}
