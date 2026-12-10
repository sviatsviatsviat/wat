package config

import (
	"cmp"
	"os"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/modules"
)

// Ext is the suffix of a module's config file.
const Ext = ".toml"

// DefaultDeps returns production dependencies backed by the OS.
func DefaultDeps() Deps {
	return Deps{ReadDir: os.ReadDir, ReadFile: os.ReadFile}
}

// Config is the validated module configuration of one repository.
type Config struct {
	// Modules is every module that Load built, in order. Each captured the
	// settings of its file while it was built, so a module the repository has
	// not enabled, and a check it has not enabled, are in the list but do
	// nothing; a command can still tell them from a module that does not exist.
	Modules []modules.Module
}

// Targets returns the native events that the hooks of the enabled modules
// handle (a module that is not enabled has no hooks): the union of their Targets, without duplicates, ordered by
// agent and then event name. It is empty when no hook is enabled, and for a
// nil Config.
func (c *Config) Targets() []common.Target {
	if c == nil {
		return nil
	}
	var out []common.Target
	for _, m := range c.Modules {
		for _, h := range m.Hooks {
			for _, t := range h.Targets() {
				if !slices.ContainsFunc(out, func(o common.Target) bool { return o.Agent == t.Agent && o.Event == t.Event }) {
					out = append(out, t)
				}
			}
		}
	}
	slices.SortFunc(out, func(a, b common.Target) int {
		return cmp.Or(strings.Compare(a.Agent, b.Agent), strings.Compare(a.Event, b.Event))
	})
	return out
}

// Events returns the sorted, deduplicated names of the native events of agent
// that the hooks of the enabled modules handle: what wat install registers for agent. It is
// empty when no hook of an enabled module targets agent.
func (c *Config) Events(agent string) []string {
	var out []string
	for _, t := range c.Targets() {
		if t.Agent == agent {
			out = append(out, t.Event)
		}
	}
	return out
}
