package doctor

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
)

func agentInstall(deps Deps, agent, path, watAbs string, expected []string) []Result {
	var results []Result

	commands, err := collectWatCommands(deps, agent, path)
	if err != nil {
		return []Result{{
			Group:   groupInstall,
			Status:  Fail,
			Message: fmt.Sprintf("%s: %v", path, err),
			Fix:     fmt.Sprintf("run wat install --agent %s", agent),
		}}
	}

	results = append(results, checkInstalledCommands(agent, watAbs, expected, commands)...)
	results = append(results, checkExpectedCoverage(agent, watAbs, expected, commands)...)

	if len(results) == 0 && len(expected) > 0 {
		results = append(results, Result{
			Group:   groupInstall,
			Status:  Pass,
			Message: fmt.Sprintf("%s: %d hook entries present", agent, len(expected)),
		})
	}
	return results
}

func checkExpectedCoverage(agent, watAbs string, expected []string, commands []installedCommand) []Result {
	var results []Result
	for _, event := range expected {
		count := 0
		for _, entry := range commands {
			if installcfg.IsWatManagedCommand(entry.command, agent, event, watAbs) {
				count++
			}
		}
		switch count {
		case 0:
			results = append(results, Result{
				Group:   groupInstall,
				Status:  Warn,
				Message: fmt.Sprintf("%s: missing hook entry for %s", agent, event),
				Fix:     fmt.Sprintf("run wat install --agent %s", agent),
			})
		case 1:
			continue
		default:
			results = append(results, Result{
				Group:   groupInstall,
				Status:  Fail,
				Message: fmt.Sprintf("%s: duplicate wat-managed entries for %s", agent, event),
				Fix:     fmt.Sprintf("run wat install --agent %s", agent),
			})
		}
	}
	return results
}

// installedCommand pairs a native config map key with its wat command.
type installedCommand struct {
	configEvent string
	command     string
}
