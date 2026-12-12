package modules

import (
	"slices"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// Registry collects the modules' checks and hooks in the order added, which is
// run order. Each module's Register fills it through its Module; nothing
// registers itself.
type Registry struct {
	config settings.Config
	agents *common.Registry
	checks []checksapi.Check
	hooks  []common.Hook
}

// NewRegistry returns an empty Registry that binds the settings of modules from
// config and resolves portable hooks with agents, which must hold every agent
// before the first hook is added.
func NewRegistry(agents *common.Registry, config settings.Config) *Registry {
	return &Registry{config: config, agents: agents}
}

// Module binds the object name of .wat.json over defaults and returns the merged
// settings, with the Module of that name.
func (r *Registry) Module[S interface{ On() bool }](name string, defaults S) (*S, Module) {
	s := defaults
	r.config.BindSettings(name, &s)
	return &s, Module{registry: r, name: name, on: s.On()}
}

func (r *Registry) addHook(module string, h common.Hook) {
	// An unadopted portable hook is never installed, and hooktest.Validate
	// rejects it.
	if native := r.agents.Adopt(h); len(native) != 0 {
		h = native
	}
	r.hooks = append(r.hooks, Hook{Module: module, Hook: h})
}

// Checks returns the enabled checks, in the order added. Each call returns a new
// slice that the caller may modify.
func (r *Registry) Checks() []checksapi.Check {
	return slices.Clone(r.checks)
}

// Hooks returns the hooks added to r, in order. Each call returns a new slice
// that the caller may modify.
func (r *Registry) Hooks() []common.Hook {
	return slices.Clone(r.hooks)
}
