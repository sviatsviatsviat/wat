package modules

import (
	"fmt"
	"regexp"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Module is a unit of repository policy compiled into wat. A repository
// enables it by committing .wat/<Name>.toml.
type Module struct {
	// Name is the module's identifier: the stem of its config file, the
	// prefix of its findings and the first part of a "module/check" argument
	// to wat check. It must satisfy ValidName and be unique among modules.
	Name string
	// Summary is a one-line description of what the module is for.
	Summary string
	// Checks are the module's checks, in the order wat check runs them. The
	// zero value is a module without checks.
	Checks []checksapi.Check
	// Hooks are the module's hooks, in the order wat hook invokes them for
	// an event that several of them handle. They are active whenever the
	// repository enables the module, and the events wat install registers for
	// it are their Targets. The zero value is a module without hooks.
	Hooks []common.Hook
	// Settings returns a new value holding the settings that all of the
	// module's hooks share, at their defaults. The keys of the file's [hooks]
	// table are the keys its Bind declares; wat reads them into it and gives it
	// to the hooks as common.Env.Settings, which a hook reads with
	// common.SettingsOf. It is setting.New[S] for the module's settings type S,
	// wrapped in a function of the module's package. Nil means the hooks take
	// no settings, and a [hooks] table is an unknown key.
	Settings func() setting.Settings
}

var validName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// ValidName reports whether name can name a module or a check: lower-case
// letters and digits in groups separated by single hyphens. The restriction
// keeps names safe as file stems, bare TOML keys and "module/check"
// arguments.
func ValidName(name string) bool {
	return validName.MatchString(name)
}

// Validate reports why mods is not a usable module list: a module, check or
// hook with an invalid or repeated name, a check without a Run function, or a
// hook that targets no native event. It returns nil for an empty list.
func Validate(mods []Module) error {
	modules := make(map[string]bool, len(mods))
	for _, m := range mods {
		if !ValidName(m.Name) {
			return fmt.Errorf("module name %q is invalid: use lower-case letters, digits and single hyphens", m.Name)
		}
		if modules[m.Name] {
			return fmt.Errorf("module %q is defined more than once", m.Name)
		}
		modules[m.Name] = true

		checks := make(map[string]bool, len(m.Checks))
		for _, c := range m.Checks {
			if !ValidName(c.Name) {
				return fmt.Errorf("module %q: check name %q is invalid: use lower-case letters, digits and single hyphens", m.Name, c.Name)
			}
			if checks[c.Name] {
				return fmt.Errorf("module %q: check %q is defined more than once", m.Name, c.Name)
			}
			checks[c.Name] = true
			if !c.Valid() {
				return fmt.Errorf("module %q: check %q has no run function: make it with checksapi.New, or checksapi.Plain with a run function", m.Name, c.Name)
			}
		}

		for i, h := range m.Hooks {
			if len(h.Targets()) == 0 {
				return fmt.Errorf("module %q: hook %d targets no native event", m.Name, i+1)
			}
		}
	}
	return nil
}

// Resolve replaces each adopted hook with a common.Group of the native hooks in
// manifest order. Hooks no manifest adopts are kept. Validate rejects a
// portable hook that remains unresolved because it has no targets. Neither mods
// nor their Hooks slices are modified.
func Resolve(mods []Module, manifests ...common.Manifest) []Module {
	out := make([]Module, len(mods))
	for i, m := range mods {
		out[i] = m
		if m.Hooks == nil {
			continue
		}
		out[i].Hooks = make([]common.Hook, len(m.Hooks))
		for j, h := range m.Hooks {
			out[i].Hooks[j] = h
			if native := adopted(h, manifests); len(native) != 0 {
				out[i].Hooks[j] = native
			}
		}
	}
	return out
}

func adopted(h common.Hook, manifests []common.Manifest) common.Group {
	var g common.Group
	for _, m := range manifests {
		if native, ok := m.Adopt(h); ok {
			g = append(g, native)
		}
	}
	return g
}
