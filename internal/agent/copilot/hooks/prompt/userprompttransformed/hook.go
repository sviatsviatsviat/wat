package userprompttransformed

import "github.com/sviatsviatsviat/wat/internal/module"

// Hook is a module hook for the GitHub Copilot UserPromptTransformed event: Name
// and Summary identify it in its module and Run handles each decoded Event. Run
// returns an Output, nil for no opinion, or an error when the hook failed.
type Hook = module.ResultHook[Event, Output]
