package userpromptsubmitted

import "github.com/sviatsviatsviat/wat/internal/module"

// Hook is a module hook for the GitHub Copilot UserPromptSubmit event: Name and
// Summary identify it in its module and Run handles each decoded Event. Run
// returns an error when the hook failed; this agent reads no response.
type Hook = module.ObserveHook[Event]
