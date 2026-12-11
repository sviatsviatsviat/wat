package doctor

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookconfig"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hostconfig/claude"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/paths"
	sdkclaude "github.com/sviatsviatsviat/wat/internal/hookapis/claude"
)

const (
	groupInstall = "install"
)

// Install verifies wat on PATH and installed hook config entries.
// Missing agent configs, missing wat-managed entries, and wat not on PATH are
// warnings: they mean hooks will not be invoked, not that the project is broken.
func Install(deps Deps, ctx Context) []Result {
	if ctx.ConfigErr != nil {
		return []Result{{
			Group:   groupInstall,
			Status:  Fail,
			Message: fmt.Sprintf("cannot verify install without a valid %s", project.FileName),
			Fix:     fmt.Sprintf("fix %s and re-run wat doctor", project.FileName),
		}}
	}
	watAbs, results := checkWatOnPath(deps)
	if ctx.ProjectErr != nil {
		// The project check already reported this failure.
		return results
	}

	configs := paths.All(ctx.Root)
	present, statFailures := statConfigs(deps, configs)
	results = append(results, statFailures...)
	events := hookconfig.Events(ctx.Hooks)
	for _, cfg := range configs {
		expected := events[cfg.Agent]
		if _, ok := present[cfg.Path]; !ok {
			if len(expected) > 0 {
				results = append(results, Result{
					Group:   groupInstall,
					Status:  Warn,
					Message: fmt.Sprintf("%s: hook config file missing", cfg.Agent),
					Fix:     fmt.Sprintf("run wat install --agent %s", cfg.Agent),
				})
			}
			continue
		}
		results = append(results, agentInstall(deps, cfg.Agent, cfg.Path, watAbs, expected)...)
	}

	results = append(results, disableAllHooks(deps, paths.ConfigPath(sdkclaude.Dialect, ctx.Root))...)
	if len(events) == 0 && FailCount(results) == 0 {
		results = append(results, Result{
			Group:   groupInstall,
			Status:  Pass,
			Message: "no enabled hook; no install entries required",
		})
	}

	return results
}

// checkWatOnPath looks wat up on PATH. It returns the absolute path that
// installed commands are compared against, or "wat" when wat is not on PATH,
// with the Pass or Warn result for the lookup.
func checkWatOnPath(deps Deps) (string, []Result) {
	watAbs, err := deps.LookPath("wat")
	if err != nil {
		return "wat", []Result{{
			Group:   groupInstall,
			Status:  Warn,
			Message: "wat not found on PATH",
			Fix:     "install wat and ensure it is on PATH (or use wat install --wat-path)",
		}}
	}
	if abs, err := filepath.Abs(watAbs); err == nil {
		watAbs = abs
	}
	return watAbs, []Result{{
		Group:   groupInstall,
		Status:  Pass,
		Message: "wat on PATH at " + watAbs,
	}}
}

// statConfigs returns the file info of each existing hook config by path. A
// config that is absent is not a failure; any other stat error is a Fail result.
func statConfigs(deps Deps, configs []paths.AgentConfig) (map[string]os.FileInfo, []Result) {
	var results []Result
	present := make(map[string]os.FileInfo, len(configs))
	for _, cfg := range configs {
		fi, err := deps.Stat(cfg.Path)
		if err == nil {
			present[cfg.Path] = fi
		} else if !errors.Is(err, os.ErrNotExist) {
			results = append(results, Result{
				Group:   groupInstall,
				Status:  Fail,
				Message: fmt.Sprintf("stat %s failed", cfg.Path),
				Fix:     "fix permissions or re-run wat install",
			})
		}
	}
	return present, results
}

func disableAllHooks(deps Deps, path string) []Result {
	if _, err := deps.Stat(path); err != nil {
		return nil
	}
	var settings claude.Settings
	if err := hookconfig.ReadFile(path, &settings, deps.ReadFile); err != nil {
		return nil
	}
	if settings.DisableAllHooks {
		return []Result{{
			Group:   groupInstall,
			Status:  Warn,
			Message: "claude disableAllHooks is true",
			Fix:     "set disableAllHooks to false in .claude/settings.json",
		}}
	}
	return nil
}
