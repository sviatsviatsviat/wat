package common

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Installer reconciles the wat hook entries in one agent's config file.
type Installer struct {
	agent   string
	adapter PortableAdapter
	config  HookConfig
}

// Install replaces the managed entries with the events targeted by in.Hooks.
// An absent config is created only when at least one event needs an entry.
func (i Installer) Install(in InstallCall) error {
	events := hookEvents(i.adapter, in.Hooks)
	path := filepath.Join(in.Root, i.config.Path())
	file, skip, err := readConfig(path, events, in)
	if err != nil || skip {
		return err
	}
	commands := make(map[string]string, len(events))
	for _, event := range events {
		commands[event] = watHookCommand(in.WatPath, i.agent, event)
	}
	managed := func(command string) bool { return isWatManagedAgentCommand(command, i.agent, in.WatPath) }
	if err := i.config.Reconcile(&file, managed, commands); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return writeConfig(path, file, in)
}

func readConfig(path string, events []string, in InstallCall) (file JSONObject, skip bool, err error) {
	if len(events) == 0 {
		absent, err := configAbsent(path, in)
		if err != nil || absent {
			return file, absent, err
		}
	}
	data, err := in.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return file, false, nil
	}
	if err != nil {
		return file, false, fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return file, false, fmt.Errorf("parse %s: %w", path, err)
	}
	return file, false, nil
}

func configAbsent(path string, in InstallCall) (bool, error) {
	_, err := in.Stat(path)
	if err == nil {
		return false, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return true, nil
	}
	return false, fmt.Errorf("stat %s: %w", path, err)
}

func writeConfig(path string, file JSONObject, in InstallCall) error {
	compact, err := file.MarshalJSON()
	if err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	var out bytes.Buffer
	if err := json.Indent(&out, compact, "", "  "); err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	out.WriteByte('\n')
	if err := in.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	if err := in.WriteFile(path, out.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
