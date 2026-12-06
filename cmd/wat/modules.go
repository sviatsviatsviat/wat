package main

import (
	claudeportable "github.com/sviatsviatsviat/wat/internal/agent/claude/portable"
	copilotportable "github.com/sviatsviatsviat/wat/internal/agent/copilot/portable"
	cursorportable "github.com/sviatsviatsviat/wat/internal/agent/cursor/portable"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/modules"
)

// compiledModules returns the modules compiled into wat with their portable
// hooks resolved by the manifests of the agents wat supports, in the order their
// hooks are listed.
func compiledModules() []module.Module {
	return module.Resolve(modules.All(), claudeportable.Manifest(), copilotportable.Manifest(), cursorportable.Manifest())
}
