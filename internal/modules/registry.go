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
	adapters map[string][]common.Adapter
	checks   []checks.Check
	hooks    map[string][]common.Hook
}

// NewRegistry returns an empty Registry that binds the settings of modules from
// config and adapts their hooks with adapters, each for the hooks of its From.
func NewRegistry(config *settings.Config, adapters []common.Adapter) *Registry {
	byFrom := map[string][]common.Adapter{}
	for _, a := range adapters {
		byFrom[a.From] = append(byFrom[a.From], a)
	}
	return &Registry{config: config, adapters: byFrom, hooks: map[string][]common.Hook{}}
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

// Hooks returns the hooks that target agent, ignoring case, in the order added.
// Each call returns a new slice that the caller may modify.
func (r *Registry) Hooks(agent string) []common.Hook {
	return slices.Clone(r.hooks[strings.ToLower(agent)])
}

func (r *Registry) addHook(h common.Hook) {
	agent := strings.ToLower(h.Target.Agent)
	r.hooks[agent] = append(r.hooks[agent], h)
}
