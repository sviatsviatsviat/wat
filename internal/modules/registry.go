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
// root creates it with the setting.Store of the modules and hands it, with the
// other dependencies of the modules, to the Register function of each module
// package, which adds the checks and hooks of its module, through Module, when
// the repository enables the module; nothing registers itself.
type Registry struct {
	// Templates collects module declarations for init when supplied.
	Templates *setting.Templates
	agents    *common.Registry
	store     setting.Store
	checks    []checksapi.Check
	hooks     []common.Hook
}

// NewRegistry returns an empty Registry that hands each module its Source in
// store and resolves the portable hooks added to it with agents, the Registry
// of the agents wat supports. Agents must hold every agent before the first
// AddHook.
func NewRegistry(agents *common.Registry, store setting.Store) *Registry {
	return &Registry{agents: agents, store: store}
}

// Module contributes file to Templates and calls add when the repository enables file.Name.
// A registry collecting only templates has no store and registers no runtime entries.
func (r *Registry) Module(file setting.Template, add func(src setting.Source)) {
	if r.Templates != nil {
		r.Templates.Add(file)
	}
	if r.store == nil {
		return
	}
	if src := r.store.Module(file.Name); src.Enabled() {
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

// PlainCheck registers a module containing one check without settings, including
// the template entry for its enabled flag. The check runs only when enabled.
func (r *Registry) PlainCheck(file setting.Template, name, summary string, run func(context.Context, *checksapi.Repo) error) {
	file.Check(name, summary, nil)
	r.Module(file, func(src setting.Source) { r.AddCheck(checksapi.Plain(src, name, summary, run)) })
}

// WithHookSettings declares the defaults of a module's hooks and calls add
// with the repository's bound settings when the module is enabled. The
// template and the running hooks own separate settings values.
func WithHookSettings[S any, P interface {
	*S
	setting.Settings
}](r *Registry, file setting.Template, add func(setting.Source, P)) {
	file.Hooks = P(new(S))
	r.Module(file, func(src setting.Source) {
		settings := P(new(S))
		src.Hooks(settings)
		add(src, settings)
	})
}
