package decisions

import (
	"context"
	"errors"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/settings"
)

// Register adds the module's check and hooks to r, with the settings that cfg
// holds for the module, enabled by default.
func Register(r *modules.Registry, cfg settings.Config) {
	s := defaultSettings()
	cfg.BindSettings(moduleName, &s)
	recordsSummary := "Decision records are numbered files in dir (default " + defaultDir + ") that follow the MADR minimal template with pros and cons and name no source code."
	r.AddCheck(checksapi.New(moduleName, "records", recordsSummary, s.Enabled && s.Records.Enabled, func(ctx context.Context, repo *checksapi.Repo) error {
		return checkRecords(ctx, repo, s.Records)
	}))
	if !s.Enabled {
		return
	}
	r.AddHook(moduleName, pretool.Hook{Run: preToolRun(&s.Hooks, existsOnBase, onDisk)})
	onStop, onSubagentStop := consent.StopHooks(stopRun(&s.Hooks, consent.Git))
	r.AddHook(moduleName, onStop)
	r.AddHook(moduleName, onSubagentStop)
}

// stopRun returns the Run of the Stop and SubagentStop hooks: before an agent
// finishes, it reports once each accepted decision record that the branch
// modified or deleted since it left its base. newRepo opens the repository at
// a root.
func stopRun(s *guardSettings, newRepo func(root string) consent.Repo) stop.Run {
	return consent.StopRun(newRepo, func() (*consent.Scan, error) {
		if len(s.Records) == 0 {
			return nil, nil
		}
		return s.scan(), nil
	})
}

// preToolRun returns the Run of the PreTool hook: it asks the user before an
// Edit or Write of an accepted decision record. Other tools, other files and
// files outside the repository get no opinion, and so does everything when the
// settings list no record, in which case git never runs. Deletes, renames and
// shell commands are left to the Stop scan.
//
// A record is accepted when base holds it. When base names no commit, a record
// that exists on disk counts as accepted, so the guard asks rather than
// assumes. Any other git error is the hook's.
func preToolRun(s *guardSettings, exists existsFunc, present onDiskFunc) pretool.Run {
	return func(ctx context.Context, env common.Env, e pretool.Event) (*pretool.Result, error) {
		if len(s.Records) == 0 {
			return nil, nil
		}
		call, err := consent.CallOf(noRead, env.Root(), e)
		if err != nil || call == nil || call.Tool == tools.ToolBash || !s.isRecord(call.Path) {
			return nil, err
		}
		accepted, err := exists(ctx, env.Root(), s.Base, call.Path)
		if errors.Is(err, branch.ErrNoBase) {
			accepted, err = present(env.Root(), call.Path), nil
		}
		if err != nil || !accepted {
			return nil, err
		}
		return pretool.Ask(consent.Reason(fmt.Sprintf("Decision guard: %s is an accepted decision record. Changing it needs the user's consent.", call.Path), s.Cite)), nil
	}
}

// existsFunc reports whether base has the file at the slash-separated path rel
// below root. Its error wraps branch.ErrNoBase when base names no commit.
type existsFunc func(ctx context.Context, root, base, rel string) (bool, error)

// onDiskFunc reports whether a file or directory exists at the slash-separated
// path rel below root.
type onDiskFunc func(root, rel string) bool

// defaultDir is the default of the dir setting of the records check.
const defaultDir = "docs/decisions"
