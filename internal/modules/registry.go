package modules

import (
	"slices"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Registry collects the checks and hooks of the modules compiled into wat, in
// the order they were added, which is the order wat runs them. The composition
// root creates it with the setting.Store of the modules and hands it, with the
// other dependencies of the modules, to the Register function of each module
// package, which adds the checks and hooks of its module, through Module, when
// the repository enables the module; nothing registers itself.
type Registry struct {
	agents *common.Registry
	store  setting.Store
	checks []checksapi.Check
	hooks  []common.Hook
}

// NewRegistry returns an empty Registry that hands each module its Source in
// store and resolves the portable hooks added to it with agents, the Registry
// of the agents wat supports. Agents must hold every agent before the first
// AddHook.
func NewRegistry(agents *common.Registry, store setting.Store) *Registry {
	return &Registry{agents: agents, store: store}
}

// Module registers the module named name when its Source in the store of r
// enables it: it records header, a one-line description of what the module is
// for, in the Source, for the header of the module's config file, and calls
// add with the Source, through which the module makes its checks and hooks,
// which add adds with AddCheck and AddHook. For a module the repository has
// not enabled it does neither, so the module registers nothing.
func (r *Registry) Module(name, header string, add func(src setting.Source)) {
	if src := r.store.Module(name); src.Enabled() {
		src.SetConfigHeader(header)
		add(src)
	}
}

// AddCheck appends c, a check made from the Source of its module. A check
// that is not enabled is added too, so that wat check can tell it from one
// that does not exist, and its Run does nothing.
func (r *Registry) AddCheck(c checksapi.Check) {
	r.checks = append(r.checks, c)
}

// AddHook appends h, a hook of the module named module. A hook that an
// agent adopts is replaced by the common.Group of its native hooks, in the
// order the agents were added; a hook no agent adopts is kept: a native hook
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
