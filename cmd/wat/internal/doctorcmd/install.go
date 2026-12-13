package doctorcmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const (
	groupInstall = "install"
)

func install(deps Deps, agents *common.Registry, project shared.Project) []result {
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

	configs := agentConfigs(agents, project.Root)
	present, statFailures := statConfigs(deps, configs)
	results = append(results, statFailures...)
	events := shared.HookEvents(project.Hooks)
	for _, cfg := range configs {
		expected := events[cfg.agent.Name]
		if _, ok := present[cfg.path]; !ok {
			if len(expected) > 0 {
				results = append(results, result{
					group:   groupInstall,
					status:  warn,
					message: fmt.Sprintf("%s: hook config file missing", cfg.agent.Name),
					fix:     fmt.Sprintf("run wat install --agent %s", cfg.agent.Name),
				})
			}
			continue
		}
		results = append(results, agentInstall(deps, agents, cfg, watAbs, expected)...)
	}

	for _, cfg := range configs {
		if _, ok := present[cfg.path]; ok {
			results = append(results, configWarnings(deps, cfg)...)
		}
	}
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

func configWarnings(deps Deps, cfg agentConfig) []result {
	// agentInstall reports a file that cannot be read.
	var file common.JSONObject
	if err := shared.ReadHookFile(cfg.path, &file, deps.ReadFile); err != nil {
		return nil
	}
	var results []result
	for _, w := range cfg.agent.Config.Warnings(file) {
		results = append(results, result{group: groupInstall, status: warn, message: w.Message, fix: w.Fix})
	}
	return results
}

type agentConfig struct {
	agent common.Agent
	path  string
}

func agentConfigs(agents *common.Registry, root string) []agentConfig {
	var configs []agentConfig
	for _, agent := range agents.Agents() {
		configs = append(configs, agentConfig{agent: agent, path: filepath.Join(root, agent.Config.Path())})
	}
	return configs
}
