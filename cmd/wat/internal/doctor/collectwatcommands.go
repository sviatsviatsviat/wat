package doctor

import (
	"encoding/json"
	"fmt"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookconfig"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hostconfig/claude"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hostconfig/copilot"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hostconfig/cursor"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
)

func collectWatCommands(deps Deps, agent, path string) ([]installedCommand, error) {
	switch agent {
	case "claude":
		return collectClaudeWatCommands(deps, path)
	case "copilot":
		return collectFlatWatCommands[copilot.File](deps, path)
	case "cursor":
		return collectFlatWatCommands[cursor.File](deps, path)
	default:
		return nil, fmt.Errorf("unknown agent %q", agent)
	}
}

func collectClaudeWatCommands(deps Deps, path string) ([]installedCommand, error) {
	var settings claude.Settings
	if err := hookconfig.ReadFile(path, &settings, deps.ReadFile); err != nil {
		return nil, err
	}
	var cmds []installedCommand
	for event, groups := range settings.Hooks {
		for _, g := range groups {
			for _, raw := range g.Hooks {
				h, err := hookconfig.ParseHandler[claude.Handler](raw)
				if err != nil {
					return nil, fmt.Errorf("%s: malformed hook entry: %w", path, err)
				}
				if h.Type == "" || h.Type == "command" {
					if installcfg.MentionsWatCommand(h.Command) {
						cmds = append(cmds, installedCommand{configEvent: event, command: h.Command})
					}
				}
			}
		}
	}
	return cmds, nil
}

func collectFlatWatCommands[F flatHooksConfig](deps Deps, path string) ([]installedCommand, error) {
	var f F
	if err := hookconfig.ReadFile(path, &f, deps.ReadFile); err != nil {
		return nil, err
	}
	return flatWatCommands(f.HooksMap(), hookconfig.ParseFlatCommand)
}

type flatHooksConfig interface {
	HooksMap() map[string][]json.RawMessage
}

func flatWatCommands(hooks map[string][]json.RawMessage, getCommand func(json.RawMessage) (string, bool)) ([]installedCommand, error) {
	var cmds []installedCommand
	for event, handlers := range hooks {
		for _, raw := range handlers {
			c, ok := getCommand(raw)
			if ok && installcfg.MentionsWatCommand(c) {
				cmds = append(cmds, installedCommand{configEvent: event, command: c})
			}
		}
	}
	return cmds, nil
}
