package exemptions

import (
	"context"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// moduleName names the module, and so the state file of its Stop scan.
const moduleName = "exemptions"

// Hooks returns the hooks of the exemptions module, in the order wat runs
// them: the PreTool hook, then the Stop and SubagentStop hooks. They read
// their rules from the settings of the module (NewSettings).
func Hooks() []common.Hook {
	return []common.Hook{
		pretool.Hook{Run: preToolRun(consent.ReadFile)},
		stop.Hook{Run: stopRun(consent.Git)},
		subagentstop.Hook{Run: stopRun(consent.Git)},
	}
}

// preToolRun returns the Run of the PreTool hook: it asks the user before an
// Edit or Write that suppresses or weakens a check. Other tools, files outside
// the repository and calls the rule finds nothing in get no opinion. read
// supplies the current text of a file that a call replaces.
func preToolRun(read consent.ReadFunc) pretool.Run {
	return func(_ context.Context, env common.Env, e pretool.Event) (*pretool.Result, error) {
		s, r, err := ruleOf(env)
		if err != nil || r.empty() {
			return nil, err
		}
		call, err := consent.CallOf(read, env.Root(), e)
		if err != nil || call == nil || call.Tool == tools.ToolBash {
			return nil, err
		}
		why := r.suppression(call.Path, call.Removed, call.Added)
		if why == "" {
			return nil, nil
		}
		return pretool.Ask(consent.Reason("Exemption guard: "+why+". Suppressing or weakening a check needs the user's consent.", s.Cite)), nil
	}
}

// stopRun returns the Run of the Stop and SubagentStop hooks: before an agent
// finishes, it reports once each suppression or weakening that the branch made
// since it left its base. newRepo opens the git repository at a root.
func stopRun(newRepo func(root string) consent.Repo) stop.Run {
	return consent.StopRun(newRepo, func(env common.Env) (*consent.Scan, error) {
		s, r, err := ruleOf(env)
		if err != nil || r.empty() {
			return nil, err
		}
		return &consent.Scan{
			Module:   moduleName,
			Header:   fmt.Sprintf("Exemption check: since %s, this branch has changes that need the user's consent:", s.Base),
			Base:     s.Base,
			Cite:     s.Cite,
			Findings: r.findings,
		}, nil
	})
}

// ruleOf returns the module's settings in env and the rule they compile to.
func ruleOf(env common.Env) (*settings, *rule, error) {
	s, ok := env.Settings().(*settings)
	if !ok {
		return nil, nil, fmt.Errorf("settings are %T, want *settings", env.Settings())
	}
	r, err := newRule(s)
	if err != nil {
		return nil, nil, err
	}
	return s, r, nil
}
