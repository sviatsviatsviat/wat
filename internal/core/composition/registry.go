package composition

import (
	"maps"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/doctor"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/core/install"
	"github.com/sviatsviatsviat/wat/internal/core/runner"
	"github.com/sviatsviatsviat/wat/internal/core/settings"
)

// Registry holds the agents and the modules' checks and hooks.
type Registry struct {
	config     *settings.Config
	base       string
	doctors    []doctor.Doctor
	installers map[string]install.Installer
	runners    map[string]runner.Runner
	checks     []checks.Check
	hooks      []hooks.Hook
}

// NewRegistry returns an empty Registry whose Module binds the settings of
// modules from config, and whose Base is "base" of config, by default "main".
func NewRegistry(config *settings.Config) *Registry {
	r := &Registry{config: config}
	if config != nil {
		r.base = "main"
		config.BindSettings("base", &r.base, func() error { return settings.NotEmpty(r.base) })
	}
	return r
}

// Base returns the revision that the checks of a branch compare it with when
// wat check gets none. It is empty without a config.
func (r *Registry) Base() string {
	return r.base
}

// Register adds agent name (its --agent value), without an event that a hook
// can handle. settings is its Doctor's, nil for none.
func (r *Registry) Register(name string, config hooks.HookConfig, settings func(file hooks.JSONObject) []doctor.Diagnosis) {
	r.RegisterRunner(name, nil, nil)
	if r.installers == nil {
		r.installers = map[string]install.Installer{}
	}
	r.installers[strings.ToLower(name)] = install.New(name, config)
	r.doctors = append(r.doctors, doctor.Doctor{Agent: name, Config: config, Settings: settings})
}

// RegisterRunner adds agent name with its events' decoders and responders. wat
// runs its hooks but does not install them: it has no Installer and no Doctor.
func (r *Registry) RegisterRunner(name string, decoders map[hooks.Target]hooks.Decoder, responders map[hooks.Target]hooks.Responder) {
	if r.runners == nil {
		r.runners = map[string]runner.Runner{}
	}
	r.runners[strings.ToLower(name)] = runner.New(decoders, responders)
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
// exists. An empty name returns all installers, sorted by agent name, and true.
func (r *Registry) Installers(name string) ([]install.Installer, bool) {
	if name == "" {
		var installers []install.Installer
		for _, agent := range slices.Sorted(maps.Keys(r.installers)) {
			installers = append(installers, r.installers[agent])
		}
		return installers, true
	}
	installer, ok := r.installers[strings.ToLower(name)]
	if !ok {
		return nil, false
	}
	return []install.Installer{installer}, true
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
// in a new slice.
func (r *Registry) Hooks(agent string) []hooks.Hook {
	var out []hooks.Hook
	for _, h := range r.hooks {
		if strings.EqualFold(h.Target.Agent, agent) {
			out = append(out, h)
		}
	}
	return out
}
