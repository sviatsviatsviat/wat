// Package modules lists the modules compiled into wat.
package modules

import "github.com/sviatsviatsviat/wat/internal/module"

// All returns every module compiled into wat, in the order wat runs their
// checks. The list is empty until a module is added to it, and callers may
// modify the returned slice. A module lists a portable hook as the Hook of a
// package under internal/portable, which cmd/wat resolves with the agents'
// manifests (see module.Resolve) before using the modules.
func All() []module.Module {
	return []module.Module{}
}
