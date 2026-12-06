package userprompttransformed

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Hook is a module hook for the GitHub Copilot UserPromptTransformed event: Run
// handles each decoded Event. Run returns an Output, nil for no opinion, or an
// error when the hook failed.
type Hook = common.ResultHook[Event, Output]
