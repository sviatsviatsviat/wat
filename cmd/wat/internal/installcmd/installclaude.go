package installcmd

import (
	"encoding/json"
	"fmt"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"

	sdkclaude "github.com/sviatsviatsviat/wat/internal/hookapis/claude"
)

func installClaude(root, watAbs string, events []string, deps Deps) error {
	path := shared.ConfigPath(sdkclaude.Dialect, root)
	file, skip, err := readConfig(path, events, deps)
	if err != nil || skip {
		return err
	}
	var hooks map[string][]shared.ClaudeMatcherGroup
	if err := file.Get(hooksKey, &hooks); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	if hooks == nil {
		hooks = map[string][]shared.ClaudeMatcherGroup{}
	}

	for event, groups := range hooks {
		groups = removeClaudeManagedGroups(groups, sdkclaude.Dialect, watAbs)
		if len(groups) == 0 {
			delete(hooks, event)
			continue
		}
		hooks[event] = groups
	}
	for _, event := range events {
		cmd := shared.WatHookCommand(watAbs, sdkclaude.Dialect, event)
		hooks[event] = upsertClaudeGroups(hooks[event], cmd, sdkclaude.Dialect, event, watAbs)
	}

	return writeHooks(path, file, hooks, deps)
}

func removeClaudeManagedGroups(groups []shared.ClaudeMatcherGroup, agent, watAbs string) []shared.ClaudeMatcherGroup {
	var out []shared.ClaudeMatcherGroup
	for _, group := range groups {
		var kept []json.RawMessage
		for _, raw := range group.Hooks {
			handler, err := shared.ParseHandler[shared.ClaudeHandler](raw)
			if err != nil || (handler.Type != "" && handler.Type != handlerTypeCommand) ||
				!shared.IsWatManagedAgentCommand(handler.Command, agent, watAbs) {
				kept = append(kept, raw)
			}
		}
		if len(kept) == 0 {
			continue
		}
		group.Hooks = kept
		out = append(out, group)
	}
	return out
}

func upsertClaudeGroups(groups []shared.ClaudeMatcherGroup, cmd, agent, event, watAbs string) []shared.ClaudeMatcherGroup {
	var out []shared.ClaudeMatcherGroup
	for _, g := range groups {
		var kept []json.RawMessage
		for _, raw := range g.Hooks {
			h, err := shared.ParseHandler[shared.ClaudeHandler](raw)
			if err != nil {
				kept = append(kept, raw)
				continue
			}
			if h.Type == "" || h.Type == handlerTypeCommand {
				if shared.IsWatManagedCommand(h.Command, agent, event, watAbs) {
					continue
				}
			}
			kept = append(kept, raw)
		}
		if len(kept) == 0 {
			continue
		}
		g.Hooks = kept
		out = append(out, g)
	}

	added := false
	for i := range out {
		if out[i].Matcher == "" && len(out[i].If) == 0 {
			raw, _ := json.Marshal(shared.ClaudeHandler{Type: handlerTypeCommand, Command: cmd})
			out[i].Hooks = append(out[i].Hooks, raw)
			added = true
			break
		}
	}
	if !added {
		raw, _ := json.Marshal(shared.ClaudeHandler{Type: handlerTypeCommand, Command: cmd})
		out = append(out, shared.ClaudeMatcherGroup{Hooks: []json.RawMessage{raw}})
	}
	return out
}
