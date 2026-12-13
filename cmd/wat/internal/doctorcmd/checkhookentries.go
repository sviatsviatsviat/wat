package doctorcmd

import (
	"fmt"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

func checkHookEntries(agents *common.Registry, agent common.Agent, file common.JSONObject, watAbs string, expected []string) []result {
	commands, err := watCommands(agent.Config, file)
	if err != nil {
		return []result{{
			group:   agent.Name,
			status:  fail,
			message: fmt.Sprintf("%s: %v", agent.Config.Path(), err),
			fix:     reinstall(agent.Name),
		}}
	}

	var results []result
	for _, entry := range commands {
		results = append(results, checkInstalledEntry(agents, agent.Name, watAbs, expected, entry)...)
	}
	for _, event := range expected {
		results = append(results, checkExpectedEvent(agent.Name, watAbs, event, commands)...)
	}
	if len(results) == 0 && len(expected) > 0 {
		results = append(results, result{
			group:   agent.Name,
			status:  pass,
			message: fmt.Sprintf("%d hook entries present", len(expected)),
		})
	}
	return results
}

func watCommands(config common.HookConfig, file common.JSONObject) ([]common.InstalledCommand, error) {
	all, err := config.Commands(file)
	if err != nil {
		return nil, err
	}
	var out []common.InstalledCommand
	for _, c := range all {
		if shared.MentionsWatCommand(c.Command) {
			out = append(out, c)
		}
	}
	return out, nil
}

func checkInstalledEntry(agents *common.Registry, agent, watAbs string, expected []string, entry common.InstalledCommand) []result {
	const editFix = "re-run wat install or fix the command in the config file"
	entryAgent, event, ok := shared.ParseWatFlags(entry.Command)
	if !ok {
		line, _, _ := strings.Cut(entry.Command, "\n")
		return []result{{group: agent, status: fail, message: "invalid wat hook command in config: " + line, fix: editFix}}
	}
	if _, err := shared.FindAgent(agents, entryAgent); err != nil {
		return []result{{group: agent, status: fail, message: fmt.Sprintf("invalid --agent %q in config command", entryAgent), fix: editFix}}
	}

	var results []result
	if entryAgent != agent {
		results = append(results, result{
			group:   agent,
			status:  warn,
			message: fmt.Sprintf("hooks[%q] has --agent %q", entry.Event, entryAgent),
			fix:     reinstall(agent),
		})
	}
	if event != entry.Event {
		results = append(results, result{
			group:   agent,
			status:  warn,
			message: fmt.Sprintf("hooks[%q] has --event %q", entry.Event, event),
			fix:     reinstall(agent),
		})
	}
	// A stale entry: no enabled hook targets its event any more.
	if shared.IsWatManagedAgentCommand(entry.Command, agent, watAbs) && !slices.Contains(expected, event) {
		results = append(results, result{
			group:   agent,
			status:  fail,
			message: fmt.Sprintf("unregistered --event %q is still installed", event),
			fix:     reinstall(agent),
		})
	}
	return results
}

func checkExpectedEvent(agent, watAbs, event string, commands []common.InstalledCommand) []result {
	count := 0
	for _, entry := range commands {
		if shared.IsWatManagedCommand(entry.Command, agent, event, watAbs) {
			count++
		}
	}
	switch count {
	case 0:
		return []result{{
			group:   agent,
			status:  warn,
			message: "missing hook entry for " + event,
			fix:     reinstall(agent),
		}}
	case 1:
		return nil
	default:
		return []result{{
			group:   agent,
			status:  fail,
			message: "duplicate wat-managed entries for " + event,
			fix:     reinstall(agent),
		}}
	}
}
