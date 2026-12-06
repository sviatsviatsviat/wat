// Package modules lists the modules compiled into wat.
package modules

import "github.com/sviatsviatsviat/wat/internal/module"

// All returns every module compiled into wat, in the order wat runs their
// checks. The list is empty until a module is added to it, and callers may
// modify the returned slice.
func All() []module.Module {
	return []module.Module{}
}
