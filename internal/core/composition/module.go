package composition

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/core/branch"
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

// AddBranchCheck is AddCheck for a check of what the branch changed since
// Repo.Base: judge gets the changes that branch.Git.Changes returns.
func (m Module) AddBranchCheck(enabled bool, name, summary string, judge func(repo *checks.Repo, changes []branch.Change) error) {
	if !m.on || !enabled {
		return
	}
	check := checks.New(m.name, name, summary, func(ctx context.Context, repo *checks.Repo) error {
		changes, err := branch.Git{Root: repo.Root}.Changes(ctx, repo.Base)
		if err != nil {
			return err
		}
		return judge(repo, changes)
	})
	check.Branch = true
	m.registry.checks = append(m.registry.checks, check)
}

// AddHook adds hs in order, unless the module is off.
func (m Module) AddHook(hs ...hooks.Hook) {
	if m.on {
		m.registry.hooks = append(m.registry.hooks, hs...)
	}
}
