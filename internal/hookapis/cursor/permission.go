package cursor

import "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"

// PermissionOutput is a Cursor permission response. A nil response leaves the
// decision to Cursor.
type PermissionOutput = event.PermissionOutput

// AskPermission requests user approval on beforeShellExecution and
// beforeMCPExecution. preToolUse accepts the JSON value without enforcing it.
func AskPermission(message string) *PermissionOutput { return event.AskPermission(message) }

// DenyPermissionWithUserMessage blocks a beforeReadFile action, which has no
// ask or agent_message, with user_message in JSON and exit 0.
func DenyPermissionWithUserMessage(message string) *PermissionOutput {
	return event.DenyPermissionUserMessage(message)
}
