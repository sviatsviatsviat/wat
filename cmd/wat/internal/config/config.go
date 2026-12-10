package config

import (
	"cmp"
	"os"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Ext is the suffix of a module's config file.
const Ext = ".toml"

// DefaultDeps returns production dependencies backed by the OS.
func DefaultDeps() Deps {
	return Deps{ReadDir: os.ReadDir, ReadFile: os.ReadFile}
}

// Config is the validated module configuration of one repository: the checks
// and hooks of the modules it enables, which captured the settings of their
// files when they were made. A module the repository has not enabled has
// neither.
type Config struct {
	// Checks are every check of the enabled modules, in the order wat check
	// runs them. A check the repository has not enabled is in the list, so
	// that wat check can tell it from one that does not exist, and does
	// nothing; Enabled tells which. Nil holds none.
	Checks []checksapi.Check
	// Hooks are the hooks of the enabled modules, in the order wat hook
	// invokes them for an event that several of them handle. Nil holds none.
	Hooks []common.Hook
}

// Targets returns the native events that the hooks handle: the union of their
// Targets, without duplicates, ordered by agent and then event name. It is
// empty when no hook is enabled, and for a nil Config.
func (c *Config) Targets() []common.Target {
	if c == nil {
		return nil
	}
	var out []common.Target
	for _, h := range c.Hooks {
		for _, t := range h.Targets() {
			if !slices.ContainsFunc(out, func(o common.Target) bool { return o.Agent == t.Agent && o.Event == t.Event }) {
				out = append(out, t)
			}
		}
	}
	slices.SortFunc(out, func(a, b common.Target) int {
		return cmp.Or(strings.Compare(a.Agent, b.Agent), strings.Compare(a.Event, b.Event))
	})
	return out
}

// Events returns the sorted, deduplicated names of the native events of agent
// that the hooks handle: what wat install registers for agent. It is empty
// when no hook targets agent.
func (c *Config) Events(agent string) []string {
	var out []string
	for _, t := range c.Targets() {
		if t.Agent == agent {
			out = append(out, t.Event)
		}
	}
	return out
}
