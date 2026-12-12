package doctorcmd

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
)

func agentInstall(deps Deps, agent, path, watAbs string, expected []string) []result {
	var results []result

	commands, err := collectWatCommands(deps, agent, path)
	if err != nil {
		return []result{{
			group:   groupInstall,
			status:  fail,
			message: fmt.Sprintf("%s: %v", path, err),
			fix:     fmt.Sprintf("run wat install --agent %s", agent),
		}}
	}

	results = append(results, checkInstalledCommands(agent, watAbs, expected, commands)...)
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

func checkExpectedCoverage(agent, watAbs string, expected []string, commands []installedCommand) []result {
	var results []result
	for _, event := range expected {
		count := 0
		for _, entry := range commands {
			if shared.IsWatManagedCommand(entry.command, agent, event, watAbs) {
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

type installedCommand struct {
	configEvent string
	command     string
}
