package modules

import (
	"slices"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Registry collects the modules compiled into wat, in the order they were
// added, which is the order wat runs their checks and hooks. The composition
// root creates it and hands it, with the dependencies of the modules, to the
// Register function of each module package, which adds its module with Add;
// nothing registers itself.
type Registry struct {
	agents *common.Registry
	mods   []Module
}

// NewRegistry returns an empty Registry that resolves the portable hooks of
// the modules added to it with agents, the Registry of the agents wat
// supports. Agents must hold every agent before the first Add.
func NewRegistry(agents *common.Registry) *Registry {
	return &Registry{agents: agents}
}

// Add appends the module named name, described by summary, whose checks and
// hooks are built by checks and hooks from the Source of the module's file in
// store. Either builder may be nil for a module without checks or without
// hooks. Each hook that an agent adopts is replaced by the common.Group of its
// native hooks, in the order the agents were added; a hook no agent adopts is
// kept: a native hook as it is, and a portable hook then targets no native
// event, so wat never selects or installs it; the test of the compiled modules
// (hooktest.Validate) rejects it. The module captures which of its checks and
// hooks src switches on: a check that is not enabled does nothing when run,
// and a module that is not enabled has no Hooks, so callers use every module
// as it is.
func (r *Registry) Add(store setting.Store, name, summary string, checks func(setting.Source) []checksapi.Check, hooks func(setting.Source) []common.Hook) {
	src := store.Module(name)
	on := src.Enabled()
	m := Module{Name: name, Summary: summary, off: !on}
	if checks != nil {
		for _, c := range checks(src) {
			if !on || !src.CheckEnabled(c.Name) {
				c = c.Disable()
			}
			m.Checks = append(m.Checks, c)
		}
	}
	if hooks != nil {
		for _, h := range hooks(src) {
			if native := r.agents.Adopt(h); len(native) != 0 {
				h = native
			}
			if on {
				m.Hooks = append(m.Hooks, h)
			}
		}
	}
	r.mods = append(r.mods, m)
}

// Modules returns the modules added to r, in order. Each call returns a new
// slice that the caller may modify.
func (r *Registry) Modules() []Module {
	return slices.Clone(r.mods)
}

// BindHooks returns the hooks builder for Add of a module whose hooks share
// the settings type S, whose pointer P implements setting.Settings: it binds a
// new S from the module's [hooks] table and returns the hooks that build makes
// with it. The hooks must not modify the settings.
func BindHooks[S any, P interface {
	*S
	setting.Settings
}](build func(P) []common.Hook) func(setting.Source) []common.Hook {
	return func(src setting.Source) []common.Hook {
		s := P(new(S))
		src.Hooks(s)
		return build(s)
	}
}
