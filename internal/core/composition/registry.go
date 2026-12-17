package composition

import (
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/core/adapters"
	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/doctor"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/core/install"
	"github.com/sviatsviatsviat/wat/internal/core/runner"
	"github.com/sviatsviatsviat/wat/internal/core/settings"
)

// Registry holds the agents, the adapters and the modules' checks and hooks, in
// the order registered.
type Registry struct {
	config     *settings.Config
	doctors    []doctor.Doctor
	installers []agentInstaller
	runners    map[string]runner.Runner
	adapters   []adapters.Adapter
	checks     []checks.Check
	hooks      []hooks.Hook
}

// NewRegistry returns an empty Registry whose Module binds the settings of
// modules from config.
func NewRegistry(config *settings.Config) *Registry {
	return &Registry{config: config}
}

// Register adds agent name (its --agent value) with its events' decoders and
// responders. failClosedExit makes it deny when wat or a hook fails; settings is
// its Doctor's, nil for none.
func (r *Registry) Register(name string, config hooks.HookConfig, failClosedExit int, settings func(file hooks.JSONObject) []doctor.Diagnosis, decoders map[hooks.Target]hooks.Decoder, responders map[hooks.Target]hooks.Responder) {
	if r.runners == nil {
		r.runners = map[string]runner.Runner{}
	}
	r.runners[strings.ToLower(name)] = runner.New(failClosedExit, decoders, responders)
	r.doctors = append(r.doctors, doctor.Doctor{Agent: name, Config: config, Settings: settings})
	r.installers = append(r.installers, agentInstaller{agent: name, install: install.New(name, config)})
}

// RegisterAdapter adds a, whatever agents are registered.
func (r *Registry) RegisterAdapter(a adapters.Adapter) {
	r.adapters = append(r.adapters, a)
}

// Module binds object name of .wat.json over defaults and returns the merged
// settings and the Module of that name. A nil validate checks nothing; the
// Registry needs a config.
func (r *Registry) Module[S interface{ On() bool }](name string, defaults S, validate func(*S) error) (*S, Module) {
	s := defaults
	var check func() error
	if validate != nil {
		check = func() error { return validate(&s) }
	}
	r.config.BindSettings(name, &s, check)
	return &s, Module{registry: r, name: name, on: s.On()}
}

// Doctors returns the doctors in the order added.
func (r *Registry) Doctors() []doctor.Doctor {
	return slices.Clone(r.doctors)
}

// Installers returns the installer for name, ignoring case, and whether it
// exists. An empty name returns all installers in registration order and true.
func (r *Registry) Installers(name string) ([]install.Installer, bool) {
	if name == "" {
		installers := make([]install.Installer, len(r.installers))
		for i, installer := range r.installers {
			installers[i] = installer.install
		}
		return installers, true
	}
	for _, installer := range r.installers {
		if strings.EqualFold(installer.agent, name) {
			return []install.Installer{installer.install}, true
		}
	}
	return nil, false
}

// Runner returns the Runner of the agent name, ignoring case, and whether one is
// registered.
func (r *Registry) Runner(name string) (runner.Runner, bool) {
	run, ok := r.runners[strings.ToLower(name)]
	return run, ok
}

// Checks returns the enabled checks, in the order added. Each call returns a new
// slice that the caller may modify.
func (r *Registry) Checks() []checks.Check {
	return slices.Clone(r.checks)
}

// Hooks returns the hooks that target agent, ignoring case, in the order added,
// each followed by what the adapters to agent make of it, in a new slice.
func (r *Registry) Hooks(agent string) []hooks.Hook {
	var out []hooks.Hook
	for _, h := range r.hooks {
		if strings.EqualFold(h.Target.Agent, agent) {
			out = append(out, h)
		}
		for _, a := range r.adapters {
			if a.From == h.Target.Agent && strings.EqualFold(a.To, agent) {
				out = append(out, a.Adapt(h)...)
			}
		}
	}
	return out
}
