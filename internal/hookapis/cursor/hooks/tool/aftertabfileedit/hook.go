package aftertabfileedit

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Hook is a module hook for the Cursor afterTabFileEdit event: Run handles each
// decoded Event. Run returns an error when the hook failed; this agent reads no
// response.
type Hook = common.ObserveHook[Event]
