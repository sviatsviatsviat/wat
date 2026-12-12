package doctorcmd

import (
	"fmt"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
)

func checkInstalledCommands(agent, watAbs string, expected []string, commands []installedCommand) []result {
	var results []result
	for _, entry := range commands {
		if r, ok := validateWatCommand(entry.command); !ok {
			results = append(results, result{
				group:   groupInstall,
				status:  fail,
				message: r,
				fix:     "re-run wat install or fix the command in the config file",
			})
			continue
		}
		parsedAgent, event, _ := shared.ParseWatFlags(entry.command)
		if parsedAgent != agent {
			results = append(results, result{
				group:   groupInstall,
				status:  warn,
				message: fmt.Sprintf("%s: hooks[%q] has --agent %q", agent, entry.configEvent, parsedAgent),
				fix:     fmt.Sprintf("run wat install --agent %s", agent),
			})
		}
		if event != entry.configEvent {
			results = append(results, result{
				group:   groupInstall,
				status:  warn,
				message: fmt.Sprintf("%s: hooks[%q] has --event %q", agent, entry.configEvent, event),
				fix:     fmt.Sprintf("run wat install --agent %s", agent),
			})
		}
		if shared.IsWatManagedAgentCommand(entry.command, agent, watAbs) &&
			!slices.Contains(expected, event) {
			results = append(results, result{
				group:   groupInstall,
				status:  fail,
				message: fmt.Sprintf("%s: unregistered --event %q is still installed", agent, event),
				fix:     fmt.Sprintf("run wat install --agent %s", agent),
			})
		}
	}
	return results
}

func validateWatCommand(command string) (string, bool) {
	agent, _, ok := shared.ParseWatFlags(command)
	if !ok {
		return "invalid wat hook command in config: " + firstLine(command), false
	}
	if err := shared.ValidateDialect(agent); err != nil {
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
