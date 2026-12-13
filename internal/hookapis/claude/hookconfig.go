package claude

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

func hookConfig() common.HookConfig {
	return common.HookConfig{Path: ".claude/settings.json", Commands: installedCommands, Reconcile: reconcile}
}

const (
	hooksKey    = "hooks"
	commandType = "command"
)

const rootPrefix = `cd "$CLAUDE_PROJECT_DIR" && `

func installedCommands(file common.JSONObject) ([]common.InstalledCommand, error) {
	var hooks map[string][]matcherGroup
	if err := file.Get(hooksKey, &hooks); err != nil {
		return nil, err
	}
	var out []common.InstalledCommand
	for event, groups := range hooks {
		for _, g := range groups {
			for _, raw := range g.Hooks {
				var h handler
				if err := json.Unmarshal(raw, &h); err != nil {
					return nil, fmt.Errorf("malformed hook entry: %w", err)
				}
				if h.Type == "" || h.Type == commandType {
					out = append(out, common.InstalledCommand{Event: event, Command: fromRoot(h.Command)})
				}
			}
		}
	}
	return out, nil
}

func disabledHooks(file common.JSONObject) []common.Diagnosis {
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
