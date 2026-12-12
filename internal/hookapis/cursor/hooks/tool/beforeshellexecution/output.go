package beforeshellexecution

import "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"

// Output is the Cursor permission response for this event. A nil value leaves
// the decision to Cursor.
type Output = event.PermissionOutput
