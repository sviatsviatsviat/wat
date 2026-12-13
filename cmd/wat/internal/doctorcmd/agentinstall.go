package doctorcmd

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

func agentInstall(deps Deps, agents *common.Registry, cfg agentConfig, watAbs string, expected []string) []result {
	var results []result
	agent, path := cfg.agent.Name, cfg.path

	commands, err := collectWatCommands(deps, cfg.agent.Config, path)
	if err != nil {
		return []result{{
			group:   groupInstall,
			status:  fail,
			message: fmt.Sprintf("%s: %v", path, err),
			fix:     fmt.Sprintf("run wat install --agent %s", agent),
		}}
	}

	results = append(results, checkInstalledCommands(agents, agent, watAbs, expected, commands)...)
	results = append(results, checkExpectedCoverage(agent, watAbs, expected, commands)...)

	if len(results) == 0 && len(expected) > 0 {
		results = append(results, result{
			group:   groupInstall,
			status:  pass,
			message: fmt.Sprintf("%s: %d hook entries present", agent, len(expected)),
		})
	}
	return results
}

func checkExpectedCoverage(agent, watAbs string, expected []string, commands []common.InstalledCommand) []result {
	var results []result
	for _, event := range expected {
		count := 0
		for _, entry := range commands {
			if shared.IsWatManagedCommand(entry.Command, agent, event, watAbs) {
				count++
			}
		}
		switch count {
		case 0:
			results = append(results, result{
				group:   groupInstall,
				status:  warn,
				message: fmt.Sprintf("%s: missing hook entry for %s", agent, event),
				fix:     fmt.Sprintf("run wat install --agent %s", agent),
			})
		case 1:
			continue
		default:
			results = append(results, result{
				group:   groupInstall,
				status:  fail,
				message: fmt.Sprintf("%s: duplicate wat-managed entries for %s", agent, event),
				fix:     fmt.Sprintf("run wat install --agent %s", agent),
			})
		}
	}
	return results
}

func collectWatCommands(deps Deps, config common.HookConfig, path string) ([]common.InstalledCommand, error) {
	var file common.JSONObject
	if err := shared.ReadHookFile(path, &file, deps.ReadFile); err != nil {
		return nil, err
	}
	all, err := config.Commands(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	var out []common.InstalledCommand
	for _, c := range all {
		if shared.MentionsWatCommand(c.Command) {
			out = append(out, c)
		}
	}
	return out, nil
}
