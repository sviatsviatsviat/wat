package installcfg

import (
	"encoding/json"
	"fmt"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookconfig"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hostconfig/claude"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/paths"

	sdkclaude "github.com/sviatsviatsviat/wat/internal/hookapis/claude"
)

func installClaude(root, watAbs string, events []string, deps Deps) error {
	path := paths.ConfigPath(sdkclaude.Dialect, root)
	file, skip, err := readConfig(path, events, deps)
	if err != nil || skip {
		return err
	}
	var hooks map[string][]claude.MatcherGroup
	if err := file.Get(hooksKey, &hooks); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	if hooks == nil {
		hooks = map[string][]claude.MatcherGroup{}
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
		cmd := WatHookCommand(watAbs, sdkclaude.Dialect, event)
		hooks[event] = UpsertClaudeGroups(hooks[event], cmd, sdkclaude.Dialect, event, watAbs)
	}

	return writeHooks(path, file, hooks, deps)
}

const handlerTypeCommand = "command"

func removeClaudeManagedGroups(groups []claude.MatcherGroup, agent, watAbs string) []claude.MatcherGroup {
	var out []claude.MatcherGroup
	for _, group := range groups {
		var kept []json.RawMessage
		for _, raw := range group.Hooks {
			handler, err := hookconfig.ParseHandler[claude.Handler](raw)
			if err != nil || (handler.Type != "" && handler.Type != handlerTypeCommand) ||
				!IsWatManagedAgentCommand(handler.Command, agent, watAbs) {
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

// UpsertClaudeGroups removes wat-managed handlers and adds cmd to a default matcher group.
func UpsertClaudeGroups(groups []claude.MatcherGroup, cmd, agent, event, watAbs string) []claude.MatcherGroup {
	var out []claude.MatcherGroup
	for _, g := range groups {
		var kept []json.RawMessage
		for _, raw := range g.Hooks {
			h, err := hookconfig.ParseHandler[claude.Handler](raw)
			if err != nil {
				kept = append(kept, raw)
				continue
			}
			if h.Type == "" || h.Type == handlerTypeCommand {
				if IsWatManagedCommand(h.Command, agent, event, watAbs) {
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
			raw, _ := hookconfig.MarshalHandler(claude.Handler{Type: handlerTypeCommand, Command: cmd})
			out[i].Hooks = append(out[i].Hooks, raw)
			added = true
			break
		}
	}
	if !added {
		raw, _ := hookconfig.MarshalHandler(claude.Handler{Type: handlerTypeCommand, Command: cmd})
		out = append(out, claude.MatcherGroup{Hooks: []json.RawMessage{raw}})
	}
	return out
}
