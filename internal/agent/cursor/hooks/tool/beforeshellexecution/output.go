package beforeshellexecution

import "github.com/sviatsviatsviat/wat/internal/agent/cursor"

// Output is the Cursor permission response for this event. A nil value leaves
// the decision to Cursor.
type Output = cursor.PermissionOutput
