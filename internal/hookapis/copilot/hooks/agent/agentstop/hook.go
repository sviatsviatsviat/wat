package agentstop

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Hook is a module hook for the Copilot Stop event; Run returns nil for no
// opinion.
type Hook = common.ResultHook[Event, *Output]
