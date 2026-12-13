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
	groupConfig  = "config"
	groupInstall = "install"
)

func runChecks(deps Deps, agents *common.Registry, project shared.Project) []result {
	config := checkConfig(deps, project)
	// The installed hooks can only be compared with a project that loaded.
	if project.Err != nil {
		return []result{config, {
			group:   groupInstall,
			status:  fail,
			message: fmt.Sprintf("cannot verify install without a valid %s", shared.WatFile),
			fix:     fmt.Sprintf("fix %s and re-run wat doctor", shared.WatFile),
		}}
	}
	watAbs, onPath := checkWatOnPath(deps)
	results := []result{config, onPath}

	events := shared.HookEvents(project.Hooks)
	for _, agent := range agents.Agents() {
		results = append(results, checkAgent(deps, agents, agent, project.Root, watAbs, events[agent.Name])...)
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

func checkConfig(deps Deps, project shared.Project) result {
	if project.Err != nil {
		return result{
			group:   groupConfig,
			status:  fail,
			message: project.Err.Error(),
			fix:     fmt.Sprintf("fix the problems named above in %s and re-run wat doctor", shared.WatFile),
		}
	}
	message := fmt.Sprintf("%s configuration is valid", shared.WatFile)
	if _, err := deps.Stat(filepath.Join(project.Root, shared.WatFile)); errors.Is(err, os.ErrNotExist) {
		message = fmt.Sprintf("no %s in %s; the defaults apply", shared.WatFile, project.Root)
	}
	return result{group: groupConfig, status: pass, message: message}
}

func checkWatOnPath(deps Deps) (string, result) {
	watAbs, err := deps.LookPath("wat")
	if err != nil {
		// The bare name still recognizes the entries installed for it.
		return "wat", result{
			group:   groupInstall,
			status:  warn,
			message: "wat not found on PATH",
			fix:     "install wat and ensure it is on PATH (or use wat install --wat-path)",
		}
	}
	if abs, err := filepath.Abs(watAbs); err == nil {
		watAbs = abs
	}
	return watAbs, result{group: groupInstall, status: pass, message: "wat on PATH at " + watAbs}
}

func checkAgent(deps Deps, agents *common.Registry, agent common.Agent, root, watAbs string, expected []string) []result {
	path := filepath.Join(root, agent.Config.Path())
	switch _, err := deps.Stat(path); {
	case errors.Is(err, os.ErrNotExist):
		if len(expected) == 0 {
			return nil
		}
		// A warning: hooks will not run, but the project is not broken.
		return []result{{
			group:   agent.Name,
			status:  warn,
			message: "hook config file missing: " + agent.Config.Path(),
			fix:     reinstall(agent.Name),
		}}
	case err != nil:
		return []result{{
			group:   agent.Name,
			status:  fail,
			message: fmt.Sprintf("stat %s failed", path),
			fix:     "fix permissions or re-run wat install",
		}}
	}

	var file common.JSONObject
	if err := shared.ReadHookFile(path, &file, deps.ReadFile); err != nil {
		return []result{{group: agent.Name, status: fail, message: err.Error(), fix: reinstall(agent.Name)}}
	}
	results := checkHookEntries(agents, agent, file, watAbs, expected)
	for _, w := range agent.Config.Warnings(file) {
		results = append(results, result{group: agent.Name, status: warn, message: w.Message, fix: w.Fix})
	}
	return results
}

func reinstall(agent string) string {
	return "run wat install --agent " + agent
}
