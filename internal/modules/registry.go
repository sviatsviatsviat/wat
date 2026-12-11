package modules

import (
	"slices"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Registry collects the checks and hooks of the modules compiled into wat, in
// the order they were added, which is the order wat runs them. The composition
// root creates it and hands it, with the settings.Config and the other
// dependencies of the modules, to the Register function of each module
// package, which adds the checks and hooks of its module; nothing registers
// itself.
type Registry struct {
	agents *common.Registry
	checks []checksapi.Check
	hooks  []common.Hook
}

// NewRegistry returns an empty Registry that resolves the portable hooks added
// to it with agents, the Registry of the agents wat supports. Agents must hold
// every agent before the first AddHook.
func NewRegistry(agents *common.Registry) *Registry {
	return &Registry{agents: agents}
}

// AddCheck appends c. A check that is not enabled is added too, so that wat
// check can tell it from one that does not exist, and its Run does nothing.
func (r *Registry) AddCheck(c checksapi.Check) {
	r.checks = append(r.checks, c)
}

// AddHook appends h, a hook of the module named module; a module that is not
// enabled does not add its hooks. A hook that an agent adopts is replaced by
// the common.Group of its native hooks, in the order the agents were added; a hook no agent adopts is kept: a native hook
// as it is, and a portable hook then targets no native event, so wat never
// selects or installs it; the test of the compiled modules (hooktest.Validate)
// rejects it. The hook is added as a Hook of the module, whose error names the
// module.
func (r *Registry) AddHook(module string, h common.Hook) {
	if native := r.agents.Adopt(h); len(native) != 0 {
		h = native
	}
	r.hooks = append(r.hooks, Hook{Module: module, Hook: h})
}

// Checks returns the checks added to r, in order. Each call returns a new
// slice that the caller may modify.
func (r *Registry) Checks() []checksapi.Check {
	return slices.Clone(r.checks)
}

// Hooks returns the hooks added to r, in order. Each call returns a new slice
// that the caller may modify.
func (r *Registry) Hooks() []common.Hook {
	return slices.Clone(r.hooks)
}
