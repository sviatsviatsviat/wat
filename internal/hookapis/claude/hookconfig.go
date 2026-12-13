package claude

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

func hookConfig() hooks.HookConfig {
	return hooks.HookConfig{Path: ".claude/settings.json", Commands: installedCommands, Reconcile: reconcile}
}

const (
	hooksKey    = "hooks"
	commandType = "command"
)

const rootPrefix = `cd "$CLAUDE_PROJECT_DIR" && `

func installedCommands(file hooks.JSONObject) ([]hooks.InstalledCommand, error) {
	var byEvent map[string][]matcherGroup
	if err := file.Get(hooksKey, &byEvent); err != nil {
		return nil, err
	}
	var out []hooks.InstalledCommand
	for event, groups := range byEvent {
		for _, g := range groups {
			for _, raw := range g.Hooks {
				var h handler
				if err := json.Unmarshal(raw, &h); err != nil {
					return nil, fmt.Errorf("malformed hook entry: %w", err)
				}
				if h.Type == "" || h.Type == commandType {
					out = append(out, hooks.InstalledCommand{Event: event, Command: fromRoot(h.Command)})
				}
			}
		}
	}
	return out, nil
}

func disabledHooks(file hooks.JSONObject) []common.Diagnosis {
	var disabled bool
	if err := file.Get("disableAllHooks", &disabled); err != nil || !disabled {
		return nil
	}
	return []common.Diagnosis{{
		Level:   common.Warn,
		Message: "disableAllHooks is true",
		Fix:     "set disableAllHooks to false in .claude/settings.json",
	}}
}

func fromRoot(command string) string {
	return strings.TrimPrefix(strings.TrimSpace(command), rootPrefix)
}
