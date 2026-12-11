package modules

import (
	"context"
	"slices"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Registry collects the checks and hooks of the modules compiled into wat, in
// the order they were added, which is the order wat runs them. The composition
// root creates it with the setting.Config of the modules and hands it, with the
// other dependencies of the modules, to the Register function of each module
// package, which adds the checks and hooks of its module through Module,
// enabled or not; nothing registers itself.
type Registry struct {
	agents *common.Registry
	cfg    setting.Config
	checks []checksapi.Check
	hooks  []common.Hook
}

// NewRegistry returns an empty Registry that hands each module its Source in
// cfg and resolves the portable hooks added to it with agents, the Registry
// of the agents wat supports. Agents must hold every agent before the first
// AddHook.
func NewRegistry(agents *common.Registry, cfg setting.Config) *Registry {
	return &Registry{agents: agents, cfg: cfg}
}

// Module calls add with the Source of the module named name, which is enabled
// unless the configuration says otherwise when on is true, and disabled when
// on is false. It always calls add, so that every module binds its settings,
// and the configuration validates and writes all of them, whether the module
// is enabled or not.
func (r *Registry) Module(name string, on bool, add func(src setting.Source)) {
	add(r.cfg.Module(name, on))
}

// AddCheck appends c, a check made from the Source of its module. A check
// that is not enabled is added too, so that wat check can tell it from one
// that does not exist, and its Run does nothing.
func (r *Registry) AddCheck(c checksapi.Check) {
	r.checks = append(r.checks, c)
}

// AddHook appends h, a hook of the module that src is the Source of, unless
// the module is not enabled, in which case h is dropped. A hook that an
// agent adopts is replaced by the common.Group of its native hooks, in the
// order the agents were added; a hook no agent adopts is kept: a native hook
// as it is, and a portable hook then targets no native event, so wat never
// selects or installs it; the test of the compiled modules (hooktest.Validate)
// rejects it. The hook is added as a Hook of the module, whose error names the
// module.
func (r *Registry) AddHook(src setting.Source, h common.Hook) {
	if !src.Enabled() {
		return
	}
	if native := r.agents.Adopt(h); len(native) != 0 {
		h = native
	}
	r.hooks = append(r.hooks, Hook{Module: src.Name(), Hook: h})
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

// PlainCheck registers the module name, which is enabled by default when on is
// true, with one check without settings. The check runs only when enabled.
func (r *Registry) PlainCheck(name string, on bool, check, summary string, run func(context.Context, *checksapi.Repo) error) {
	r.Module(name, on, func(src setting.Source) { r.AddCheck(checksapi.Plain(src, check, summary, run)) })
}

// WithHookSettings registers the module name, which is enabled by default when
// on is true, and calls add with its Source and the module's hook settings:
// def merged with the module's hooks table, always bound so that the
// configuration validates and writes the table. add receives a pointer to a
// copy of def that no other module shares.
func WithHookSettings[S any](r *Registry, name string, on bool, def S, add func(setting.Source, *S)) {
	r.Module(name, on, func(src setting.Source) {
		s := def
		src.Hooks(&s)
		add(src, &s)
	})
}
