package decisions

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// moduleName names the module, and so the state file of its Stop scan.
const moduleName = "decisions"

// Hooks returns the hooks of the decisions module, in the order wat runs them:
// the PreTool hook, then the Stop and SubagentStop hooks. They read their
// settings from the module's (NewSettings).
func Hooks() []common.Hook {
	return []common.Hook{
		pretool.Hook{Run: preToolRun(existsOnBase, onDisk)},
		stop.Hook{Run: stopRun(consent.Git)},
		subagentstop.Hook{Run: stopRun(consent.Git)},
	}
}

// existsFunc reports whether base has the file at the slash-separated path rel
// below root. Its error wraps branch.ErrNoBase when base names no commit.
type existsFunc func(ctx context.Context, root, base, rel string) (bool, error)

// existsOnBase is the existsFunc that asks git.
func existsOnBase(ctx context.Context, root, base, rel string) (bool, error) {
	return branch.Git{Root: root}.ExistsOnBase(ctx, base, rel)
}

// onDiskFunc reports whether a file or directory exists at the slash-separated
// path rel below root.
type onDiskFunc func(root, rel string) bool

// onDisk is the onDiskFunc that reads the file system.
func onDisk(root, rel string) bool {
	_, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
	return err == nil
}

// noRead stands in for a consent.ReadFunc: the guard judges the path of a
// call, never its text, so it reads no file.
func noRead(string, string) (string, error) { return "", nil }

// stopRun returns the Run of the Stop and SubagentStop hooks: before an agent
// finishes, it reports once each accepted decision record that the branch
// modified or deleted since it left its base. newRepo opens the repository at
// a root.
func stopRun(newRepo func(root string) consent.Repo) stop.Run {
	return consent.StopRun(newRepo, func(env common.Env) (*consent.Scan, error) {
		s, err := common.SettingsOf[guardSettings](env)
		if err != nil || len(s.Records) == 0 {
			return nil, err
		}
		return s.scan(), nil
	})
}

// scan returns the Scan of the settings, which list a record.
func (s *guardSettings) scan() *consent.Scan {
	return &consent.Scan{
		Module:   moduleName,
		Header:   fmt.Sprintf("Decision check: since %s, this branch changed accepted decision records:", s.Base),
		Base:     s.Base,
		Cite:     s.Cite,
		Findings: s.findings,
	}
}

// findings returns a finding for each change to a decision record that the
// merge base had: a record the branch added is not yet accepted.
func (s *guardSettings) findings(changes []branch.Change) []string {
	var out []string
	for _, c := range changes {
		if c.OldExists && s.isRecord(c.Path) {
			out = append(out, "a change to the accepted decision record "+c.Path)
		}
	}
	return out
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
func preToolRun(exists existsFunc, present onDiskFunc) pretool.Run {
	return func(ctx context.Context, env common.Env, e pretool.Event) (*pretool.Result, error) {
		s, err := common.SettingsOf[guardSettings](env)
		if err != nil || len(s.Records) == 0 {
			return nil, err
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
		return pretool.Ask(consent.Reason("Decision guard: "+call.Path+" is an accepted decision record. Changing it needs the user's consent.", s.Cite)), nil
	}
}
