package modules

import (
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/settings"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Registry collects the modules' checks and hooks in the order added, which is
// run order. Each module's Register fills it through its Module; nothing
// registers itself.
type Registry struct {
	config   *settings.Config
	adapters map[string]common.Adapter
	checks   []checks.Check
	hooks    map[string][]common.Hook
}

// NewRegistry returns an empty Registry that binds the settings of modules from
// config and adapts their hooks to each agent of adapters, keyed by lower-case
// name.
func NewRegistry(config *settings.Config, adapters map[string]common.Adapter) *Registry {
	return &Registry{config: config, adapters: adapters, hooks: map[string][]common.Hook{}}
}

// Module binds the object name of .wat.json over defaults and returns the merged
// settings, with the Module of that name. A nil validate checks nothing.
func (r *Registry) Module[S interface{ On() bool }](name string, defaults S, validate func(*S) error) (*S, Module) {
	s := defaults
	var check func() error
	if validate != nil {
		check = func() error { return validate(&s) }
	}
	r.config.BindSettings(name, &s, check)
	return &s, Module{registry: r, name: name, on: s.On()}
}

// Checks returns the enabled checks, in the order added. Each call returns a new
// slice that the caller may modify.
func (r *Registry) Checks() []checks.Check {
	return slices.Clone(r.checks)
}

// Hooks returns the native hooks of agent, ignoring case, in the order added.
// Each call returns a new slice that the caller may modify.
func (r *Registry) Hooks(agent string) []common.Hook {
	return slices.Clone(r.hooks[strings.ToLower(agent)])
}
