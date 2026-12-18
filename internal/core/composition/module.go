package composition

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Module adds the checks and hooks of one module, under its name and subject to
// its switch. Registry.Module makes it.
type Module struct {
	registry *Registry
	name     string
	on       bool
}

// AddCheck adds the check "<module>.<name>" if both enabled and the module's
// switch are on. A check that is off is, to wat check, one that does not exist.
func (m Module) AddCheck(enabled bool, name, summary string, run func(ctx context.Context, repo *checks.Repo) error) {
	if m.on && enabled {
		m.registry.checks = append(m.registry.checks, checks.New(m.name, name, summary, run))
	}
}

// AddCommitMessageCheck is AddCheck for a check that judges the commit message
// in Repo.CommitMessage.
func (m Module) AddCommitMessageCheck(enabled bool, name, summary string, run func(ctx context.Context, repo *checks.Repo) error) {
	if m.on && enabled {
		check := checks.New(m.name, name, summary, run)
		check.NeedsCommitMessage = true
		m.registry.checks = append(m.registry.checks, check)
	}
}

// AddHook adds hs in order, unless the module is off. Registry.Hooks adapts
// them with the adapters registered by then.
func (m Module) AddHook(hs ...hooks.Hook) {
	if m.on {
		m.registry.hooks = append(m.registry.hooks, hs...)
	}
}
