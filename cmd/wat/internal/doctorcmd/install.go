package doctorcmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	sdkclaude "github.com/sviatsviatsviat/wat/internal/hookapis/claude"
	sdkcopilot "github.com/sviatsviatsviat/wat/internal/hookapis/copilot"
	sdkcursor "github.com/sviatsviatsviat/wat/internal/hookapis/cursor"
)

const (
	groupInstall = "install"
)

func install(deps Deps, project shared.Project) []result {
	// Missing entries are warnings: hooks will not run, but the project is not
	// broken.
	if project.Err != nil {
		return []result{{
			group:   groupInstall,
			status:  fail,
			message: fmt.Sprintf("cannot verify install without a valid %s", shared.WatFile),
			fix:     fmt.Sprintf("fix %s and re-run wat doctor", shared.WatFile),
		}}
	}
	watAbs, results := checkWatOnPath(deps)

	configs := agentConfigs(project.Root)
	present, statFailures := statConfigs(deps, configs)
	results = append(results, statFailures...)
	events := shared.HookEvents(project.Hooks)
	for _, cfg := range configs {
		expected := events[cfg.agent]
		if _, ok := present[cfg.path]; !ok {
			if len(expected) > 0 {
				results = append(results, result{
					group:   groupInstall,
					status:  warn,
					message: fmt.Sprintf("%s: hook config file missing", cfg.agent),
					fix:     fmt.Sprintf("run wat install --agent %s", cfg.agent),
				})
			}
			continue
		}
		results = append(results, agentInstall(deps, cfg.agent, cfg.path, watAbs, expected)...)
	}

	results = append(results, disableAllHooks(deps, shared.ConfigPath(sdkclaude.Dialect, project.Root))...)
	if len(events) == 0 && failCount(results) == 0 {
		results = append(results, result{
			group:   groupInstall,
			status:  pass,
			message: "no enabled hook; no install entries required",
		})
	}

	return results
}

func checkWatOnPath(deps Deps) (string, []result) {
	watAbs, err := deps.LookPath("wat")
	if err != nil {
		return "wat", []result{{
			group:   groupInstall,
			status:  warn,
			message: "wat not found on PATH",
			fix:     "install wat and ensure it is on PATH (or use wat install --wat-path)",
		}}
	}
	if abs, err := filepath.Abs(watAbs); err == nil {
		watAbs = abs
	}
	return watAbs, []result{{
		group:   groupInstall,
		status:  pass,
		message: "wat on PATH at " + watAbs,
	}}
}

func statConfigs(deps Deps, configs []agentConfig) (map[string]os.FileInfo, []result) {
	var results []result
	present := make(map[string]os.FileInfo, len(configs))
	for _, cfg := range configs {
		fi, err := deps.Stat(cfg.path)
		if err == nil {
			present[cfg.path] = fi
		} else if !errors.Is(err, os.ErrNotExist) {
			results = append(results, result{
				group:   groupInstall,
				status:  fail,
				message: fmt.Sprintf("stat %s failed", cfg.path),
				fix:     "fix permissions or re-run wat install",
			})
		}
	}
	return present, results
}

func disableAllHooks(deps Deps, path string) []result {
	if _, err := deps.Stat(path); err != nil {
		return nil
	}
	var settings claudeSettings
	if err := shared.ReadHookFile(path, &settings, deps.ReadFile); err != nil {
		return nil
	}
	if settings.DisableAllHooks {
		return []result{{
			group:   groupInstall,
			status:  warn,
			message: "claude disableAllHooks is true",
			fix:     "set disableAllHooks to false in .claude/settings.json",
		}}
	}
	return nil
}

type agentConfig struct {
	agent string
	path  string
}

func agentConfigs(root string) []agentConfig {
	var configs []agentConfig
	for _, agent := range []string{sdkclaude.Dialect, sdkcopilot.Dialect, sdkcursor.Dialect} {
		configs = append(configs, agentConfig{agent: agent, path: shared.ConfigPath(agent, root)})
	}
	return configs
}

type claudeSettings struct {
	Hooks           map[string][]shared.ClaudeMatcherGroup `json:"hooks"`
	DisableAllHooks bool                                   `json:"disableAllHooks,omitempty"`
}
