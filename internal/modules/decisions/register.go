package decisions

import (
	"context"
	"errors"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// Register adds the module's check and hooks to r, with the settings .wat.json
// holds for the module, enabled by default.
func Register(r *composition.Registry) {
	s, m := r.Module(moduleName, defaultSettings(), (*moduleSettings).Validate)
	// MADR 4.0.0 is at https://adr.github.io/madr/; the pros and cons come from
	// its full template.
	recordsSummary := "Decision records are numbered files in dir (default " + defaultDir + ") that follow the MADR minimal template with pros and cons and name no source code."
	m.AddCheck(s.Records.Enabled, "records", recordsSummary, func(ctx context.Context, repo *checks.Repo) error {
		return checkRecords(ctx, repo, s.Records)
	})
	m.AddHook(consent.GuardHooks(preToolRun(&s.Hooks, existsOnBase, onDisk), stopRun(&s.Hooks, consent.Git))...)
}

func stopRun(s *guardSettings, newRepo func(root string) consent.Repo) portable.StopRun {
	return consent.StopRun(newRepo, func() (*consent.Scan, error) {
		if len(s.Records) == 0 {
			return nil, nil
		}
		return s.scan(), nil
	})
}

func preToolRun(s *guardSettings, exists existsFunc, present onDiskFunc) portable.PreToolRun {
	return func(ctx context.Context, env hooks.Env, e portable.PreToolEvent) (*portable.PreToolResult, error) {
		if len(s.Records) == 0 {
			return nil, nil
		}
		call, err := consent.CallOf(ctx, noRead, env, e)
		if err != nil || call == nil || call.Tool == portable.ToolBash || !s.isRecord(call.Path) {
			return nil, err
		}
		accepted, err := exists(ctx, call.Root, s.Base, call.Path)
		if errors.Is(err, branch.ErrNoBase) {
			accepted, err = present(call.Root, call.Path), nil
		}
		if err != nil || !accepted {
			return nil, err
		}
		return portable.Ask(consent.Reason(fmt.Sprintf("Decision guard: %s is an accepted decision record. Changing it needs the user's consent.", call.Path), s.Cite)), nil
	}
}

type existsFunc func(ctx context.Context, root, base, rel string) (bool, error)

type onDiskFunc func(root, rel string) bool

const defaultDir = "docs/decisions"
