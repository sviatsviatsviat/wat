package main

import (
	claudeportable "github.com/sviatsviatsviat/wat/internal/hookapis/claude/portable"
	copilotportable "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/portable"
	cursorportable "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/portable"
	"github.com/sviatsviatsviat/wat/internal/modules"
)

// compiledModules returns the modules compiled into wat with their portable
// hooks resolved by the manifests of the agents wat supports, in the order their
// hooks are listed.
func compiledModules() []modules.Module {
	return modules.Resolve(modules.All(), claudeportable.Manifest(), copilotportable.Manifest(), cursorportable.Manifest())
}
