package afteragentresponse

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Hook is a module hook for the Cursor afterAgentResponse event: Run handles
// each decoded Event. Run returns an error when the hook failed; this agent
// reads no response.
type Hook = common.ObserveHook[Event]
