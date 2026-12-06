package modules

import (
	"github.com/sviatsviatsviat/wat/internal/modules/agentcontext"
	"github.com/sviatsviatsviat/wat/internal/modules/changelog"
	"github.com/sviatsviatsviat/wat/internal/modules/cipins"
	"github.com/sviatsviatsviat/wat/internal/modules/decisions"
	"github.com/sviatsviatsviat/wat/internal/modules/dependencies"
	"github.com/sviatsviatsviat/wat/internal/modules/docs"
	"github.com/sviatsviatsviat/wat/internal/modules/exemptions"
	"github.com/sviatsviatsviat/wat/internal/modules/files"
)

// All returns every module compiled into wat, in the order wat runs their
// checks. Each call returns a new slice that callers may modify. A module's
// checks and hooks live in its package under internal/modules, named after
// the module; this list gives the module its name and summary. A module lists
// a portable hook as the Hook of a package under internal/hookapis/portable,
// which cmd/wat resolves with the agents' manifests (see Resolve) before using
// the modules.
func All() []Module {
	return []Module{
		{Name: "agent-context", Summary: "The agent instructions are wired the same way for every agent.", Checks: agentcontext.Checks()},
		{Name: "docs", Summary: "Markdown documentation stays consistent with the repository's files.", Checks: docs.Checks()},
		{Name: "files", Summary: "The files git tracks stay small.", Checks: files.Checks()},
		{Name: "decisions", Summary: "Architecture decision records follow the MADR minimal template, with its pros and cons.", Checks: decisions.Checks(), Hooks: decisions.Hooks(), Settings: decisions.NewSettings},
		{Name: "changelog", Summary: "CHANGELOG.md follows Keep a Changelog.", Checks: changelog.Checks()},
		{Name: "ci-pins", Summary: "The actions that CI runs are pinned to exact versions.", Checks: cipins.Checks()},
		{Name: "exemptions", Summary: "An agent asks the user before it suppresses or weakens a check.", Hooks: exemptions.Hooks(), Settings: exemptions.NewSettings},
		{Name: "dependencies", Summary: "An agent asks the user before it adds a dependency.", Hooks: dependencies.Hooks(), Settings: dependencies.NewSettings},
	}
}
