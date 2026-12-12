package modules

import (
	"slices"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// Registry collects the modules' checks and hooks in the order added, which is
// run order. Each module's Register fills it; nothing registers itself.
type Registry struct {
	settings.Config
	agents *common.Registry
	checks []checksapi.Check
	hooks  []common.Hook
}

// NewRegistry returns an empty Registry whose modules bind their settings from
// cfg. It resolves portable hooks with agents, which must hold every agent
// before the first AddHook.
func NewRegistry(agents *common.Registry, cfg settings.Config) *Registry {
	return &Registry{Config: cfg, agents: agents}
}

// AddCheck appends c if enabled, so a check that is switched off is, to wat
// check, one that does not exist.
func (r *Registry) AddCheck(enabled bool, c checksapi.Check) {
	if enabled {
		r.checks = append(r.checks, c)
	}
}

// AddHook appends a module's hook, resolved to the agents' native hooks. An
// unadopted portable hook is never installed, and hooktest.Validate rejects
// it.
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
