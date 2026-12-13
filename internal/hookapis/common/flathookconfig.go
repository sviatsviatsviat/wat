package common

import (
	"encoding/json"
	"errors"
	"slices"
)

// FlatHookConfig is the HookConfig of a file that lists, per event, its command
// handlers directly, as Copilot and Cursor do.
type FlatHookConfig struct {
	// File is what Path returns.
	File string
	// Cwd is the "cwd" of each written handler; empty omits it.
	Cwd string
}

const (
	flatVersionKey = "version"
	flatHooksKey   = "hooks"
)

// Path returns File.
func (c FlatHookConfig) Path() string { return c.File }

// Commands returns the handlers whose type is empty or command; others are not
// commands.
func (FlatHookConfig) Commands(file JSONObject) ([]InstalledCommand, error) {
	var hooks map[string][]json.RawMessage
	if err := file.Get(flatHooksKey, &hooks); err != nil {
		return nil, err
	}
	var out []InstalledCommand
	for event, handlers := range hooks {
		for _, raw := range handlers {
			if command, ok := flatCommand(raw); ok {
				out = append(out, InstalledCommand{Event: event, Command: command})
			}
		}
	}
	return out, nil
}

// Reconcile also sets "version" to 1 when file has none.
func (c FlatHookConfig) Reconcile(file *JSONObject, managed func(string) bool, commands map[string]string) error {
	var version int
	var hooks map[string][]json.RawMessage
	if err := errors.Join(file.Get(flatVersionKey, &version), file.Get(flatHooksKey, &hooks)); err != nil {
		return err
	}
	if version == 0 {
		if err := file.Set(flatVersionKey, 1); err != nil {
			return err
		}
	}
	if hooks == nil {
		hooks = map[string][]json.RawMessage{}
	}
	for event, handlers := range hooks {
		kept := slices.DeleteFunc(handlers, func(raw json.RawMessage) bool {
			command, ok := flatCommand(raw)
			return ok && managed(command)
		})
		if len(kept) == 0 {
			delete(hooks, event)
			continue
		}
		hooks[event] = kept
	}
	for event, command := range commands {
		raw, err := json.Marshal(flatHandler{Type: commandHandlerType, Command: command, Cwd: c.Cwd})
		if err != nil {
			return err
		}
		hooks[event] = append(hooks[event], raw)
	}
	return file.Set(flatHooksKey, hooks)
}

// Warnings returns none: no setting of the file turns hooks off.
func (FlatHookConfig) Warnings(JSONObject) []ConfigWarning { return nil }

const commandHandlerType = "command"

func flatCommand(raw json.RawMessage) (string, bool) {
	var h flatHandler
	if err := json.Unmarshal(raw, &h); err != nil {
		return "", false
	}
	return h.Command, h.Type == "" || h.Type == commandHandlerType
}
