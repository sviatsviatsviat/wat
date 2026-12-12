package installcmd

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	sdkcopilot "github.com/sviatsviatsviat/wat/internal/hookapis/copilot"
)

const versionKey = "version"

func installFlat(root, agent, watAbs string, events []string, deps Deps) error {
	path := shared.ConfigPath(agent, root)
	file, skip, err := readConfig(path, events, deps)
	if err != nil || skip {
		return err
	}
	var version int
	var hooks map[string][]json.RawMessage
	if err := errors.Join(file.Get(versionKey, &version), file.Get(hooksKey, &hooks)); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	if version == 0 {
		if err := file.Set(versionKey, 1); err != nil {
			return fmt.Errorf("encode %s: %w", path, err)
		}
	}
	if hooks == nil {
		hooks = map[string][]json.RawMessage{}
	}
	// Cursor runs project hooks from the project root
	// (https://cursor.com/docs/hooks). Copilot resolves cwd against the
	// repository root, and does not document where a command without one runs
	// (https://docs.github.com/en/copilot/reference/hooks-configuration).
	var cwd string
	if agent == sdkcopilot.Dialect {
		cwd = "."
	}
	marshal := func(cmd string) json.RawMessage {
		raw, _ := marshalFlatCommand(cmd, cwd)
		return raw
	}
	reconcileFlatHookEvents(hooks, agent, watAbs, events, shared.ParseFlatCommand, marshal)
	return writeHooks(path, file, hooks, deps)
}

func reconcileFlatHookEvents(hooks map[string][]json.RawMessage, agent, watAbs string, events []string, parseCommand func(json.RawMessage) (string, bool), marshalCommand func(string) json.RawMessage) {
	for event, handlers := range hooks {
		var kept []json.RawMessage
		for _, raw := range handlers {
			command, ok := parseCommand(raw)
			if ok && shared.IsWatManagedAgentCommand(command, agent, watAbs) {
				continue
			}
			kept = append(kept, raw)
		}
		if len(kept) == 0 {
			delete(hooks, event)
			continue
		}
		hooks[event] = kept
	}
	for _, event := range events {
		cmd := shared.WatHookCommand(watAbs, agent, event)
		hooks[event] = upsertFlatHandlers(hooks[event], cmd, agent, event, watAbs, parseCommand, marshalCommand)
	}
}

func upsertFlatHandlers(existing []json.RawMessage, cmd, agent, event, watAbs string, getCommand func(json.RawMessage) (string, bool), makeHandler func(string) json.RawMessage) []json.RawMessage {
	var out []json.RawMessage
	for _, raw := range existing {
		c, ok := getCommand(raw)
		if ok && shared.IsWatManagedCommand(c, agent, event, watAbs) {
			continue
		}
		out = append(out, raw)
	}
	out = append(out, makeHandler(cmd))
	return out
}

func marshalFlatCommand(command, cwd string) (json.RawMessage, error) {
	return json.Marshal(shared.FlatCommandHandler{Type: handlerTypeCommand, Command: command, Cwd: cwd})
}
