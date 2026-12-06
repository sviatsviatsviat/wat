package modules

// All returns every module compiled into wat, in the order wat runs their
// checks. The list is empty until a module is added to it, and callers may
// modify the returned slice. A module lists a portable hook as the Hook of a
// package under internal/hookapis/portable, which cmd/wat resolves with the
// agents' manifests (see Resolve) before using the modules.
func All() []Module {
	return []Module{}
}
