package doctor

import (
	"fmt"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/dialect"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
)

func checkInstalledCommands(agent, watAbs string, expected []string, commands []installedCommand) []Result {
	var results []Result
	for _, entry := range commands {
		if r, ok := validateWatCommand(entry.command); !ok {
			results = append(results, Result{
				Group:   groupInstall,
				Status:  fail,
				Message: r,
				Fix:     "re-run wat install or fix the command in the config file",
			})
			continue
		}
		parsedAgent, event, _ := installcfg.ParseWatFlags(entry.command)
		if parsedAgent != agent {
			results = append(results, Result{
				Group:   groupInstall,
				Status:  warn,
				Message: fmt.Sprintf("%s: hooks[%q] has --agent %q", agent, entry.configEvent, parsedAgent),
				Fix:     fmt.Sprintf("run wat install --agent %s", agent),
			})
		}
		if event != entry.configEvent {
			results = append(results, Result{
				Group:   groupInstall,
				Status:  warn,
				Message: fmt.Sprintf("%s: hooks[%q] has --event %q", agent, entry.configEvent, event),
				Fix:     fmt.Sprintf("run wat install --agent %s", agent),
			})
		}
		if installcfg.IsWatManagedAgentCommand(entry.command, agent, watAbs) &&
			!slices.Contains(expected, event) {
			results = append(results, Result{
				Group:   groupInstall,
				Status:  fail,
				Message: fmt.Sprintf("%s: unregistered --event %q is still installed", agent, event),
				Fix:     fmt.Sprintf("run wat install --agent %s", agent),
			})
		}
	}
	return results
}

func validateWatCommand(command string) (string, bool) {
	agent, _, ok := installcfg.ParseWatFlags(command)
	if !ok {
		return "invalid wat hook command in config: " + firstLine(command), false
	}
	if err := dialect.Validate(agent); err != nil {
		return fmt.Sprintf("invalid --agent %q in config command", agent), false
	}
	return "", true
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
