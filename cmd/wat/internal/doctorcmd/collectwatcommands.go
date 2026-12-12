package doctorcmd

import (
	"encoding/json"
	"fmt"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
)

func collectWatCommands(deps Deps, agent, path string) ([]installedCommand, error) {
	switch agent {
	case "claude":
		return collectClaudeWatCommands(deps, path)
	case "copilot", "cursor":
		return collectFlatWatCommands(deps, path)
	default:
		return nil, fmt.Errorf("unknown agent %q", agent)
	}
}

func collectClaudeWatCommands(deps Deps, path string) ([]installedCommand, error) {
	var settings claudeSettings
	if err := shared.ReadHookFile(path, &settings, deps.ReadFile); err != nil {
		return nil, err
	}
	var cmds []installedCommand
	for event, groups := range settings.Hooks {
		for _, g := range groups {
			for _, raw := range g.Hooks {
				h, err := shared.ParseHandler[shared.ClaudeHandler](raw)
				if err != nil {
					return nil, fmt.Errorf("%s: malformed hook entry: %w", path, err)
				}
				if h.Type == "" || h.Type == "command" {
					if shared.MentionsWatCommand(h.Command) {
						cmds = append(cmds, installedCommand{configEvent: event, command: h.Command})
					}
				}
			}
		}
	}
	return cmds, nil
}

func collectFlatWatCommands(deps Deps, path string) ([]installedCommand, error) {
	var f flatFile
	if err := shared.ReadHookFile(path, &f, deps.ReadFile); err != nil {
		return nil, err
	}
	return flatWatCommands(f.Hooks, shared.ParseFlatCommand)
}

type flatFile struct {
	Hooks map[string][]json.RawMessage `json:"hooks"`
}

func flatWatCommands(hooks map[string][]json.RawMessage, getCommand func(json.RawMessage) (string, bool)) ([]installedCommand, error) {
	var cmds []installedCommand
	for event, handlers := range hooks {
		for _, raw := range handlers {
			c, ok := getCommand(raw)
			if ok && shared.MentionsWatCommand(c) {
				cmds = append(cmds, installedCommand{configEvent: event, command: c})
			}
		}
	}
	return cmds, nil
}
