package adapters

import "github.com/sviatsviatsviat/wat/internal/core/hooks"

// Adapter makes the hooks of agent To that run a hook of agent From.
type Adapter struct {
	// From is the Target.Agent of the hooks that Adapt takes; it is never
	// called with another.
	From string
	// To is the Target.Agent of the hooks that Adapt returns.
	To string
	// Adapt returns the hooks of To that run h, none when To does not support
	// it.
	Adapt func(h hooks.Hook) []hooks.Hook
}
