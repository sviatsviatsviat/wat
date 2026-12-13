package common

import (
	"encoding/json"
	"errors"
	"slices"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// FlatHookConfig describes a file that lists, per event, its command
// handlers directly, as Copilot and Cursor do.
type FlatHookConfig struct {
	// File is the HookConfig's Path.
	File string
	// Cwd is the "cwd" of each written handler; empty omits it.
	Cwd string
}

const (
	flatVersionKey = "version"
	flatHooksKey   = "hooks"
)

// HookConfig returns the HookConfig of the file.
func (c FlatHookConfig) HookConfig() hooks.HookConfig {
	return hooks.HookConfig{Path: c.File, Commands: c.Commands, Reconcile: c.Reconcile}
}

// Commands returns the handlers whose type is empty or command; others are not
// commands.
func (FlatHookConfig) Commands(file hooks.JSONObject) ([]hooks.InstalledCommand, error) {
	var byEvent map[string][]json.RawMessage
	if err := file.Get(flatHooksKey, &byEvent); err != nil {
		return nil, err
	}
	var out []hooks.InstalledCommand
	for event, handlers := range byEvent {
		for _, raw := range handlers {
			if command, ok := flatCommand(raw); ok {
				out = append(out, hooks.InstalledCommand{Event: event, Command: command})
			}
		}
	}
	return out, nil
}

// Reconcile also sets "version" to 1 when file has none.
func (c FlatHookConfig) Reconcile(file *hooks.JSONObject, managed func(string) bool, commands map[string]string) error {
	var version int
	var byEvent map[string][]json.RawMessage
	if err := errors.Join(file.Get(flatVersionKey, &version), file.Get(flatHooksKey, &byEvent)); err != nil {
		return err
	}
	if version == 0 {
		if err := file.Set(flatVersionKey, 1); err != nil {
			return err
		}
	}
	if byEvent == nil {
		byEvent = map[string][]json.RawMessage{}
	}
	for event, handlers := range byEvent {
		kept := slices.DeleteFunc(handlers, func(raw json.RawMessage) bool {
			command, ok := flatCommand(raw)
			return ok && managed(command)
		})
		if len(kept) == 0 {
			delete(byEvent, event)
			continue
		}
		byEvent[event] = kept
	}
	for event, command := range commands {
		var added hooks.JSONObject
		err := errors.Join(added.Set("type", commandHandlerType), added.Set("command", command))
		if c.Cwd != "" {
			err = errors.Join(err, added.Set("cwd", c.Cwd))
		}
		if err != nil {
			return err
		}
		raw, err := added.MarshalJSON()
		if err != nil {
			return err
		}
		byEvent[event] = append(byEvent[event], raw)
	}
	return file.Set(flatHooksKey, byEvent)
}

const commandHandlerType = "command"

func flatCommand(raw json.RawMessage) (string, bool) {
	var h flatHandler
	if err := json.Unmarshal(raw, &h); err != nil {
		return "", false
	}
	return h.Command, h.Type == "" || h.Type == commandHandlerType
}
