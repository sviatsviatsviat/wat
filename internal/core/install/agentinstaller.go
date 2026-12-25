package install

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// New returns the Installer of agent, whose hook config file has the format
// config.
func New(agent string, config hooks.HookConfig) Installer {
	return agentInstaller{agent: agent, config: config}.install
}

type agentInstaller struct {
	agent  string
	config hooks.HookConfig
}

func (i agentInstaller) install(in Call) error {
	path := filepath.Join(in.Root, i.config.Path)
	absent, err := configAbsent(path, in)
	if err != nil || absent {
		return err
	}
	file, err := readConfig(path, in)
	if err != nil {
		return err
	}
	managed := func(command string) bool {
		c, ok := in.ParseHookCommand(command)
		return ok && c.ManagedFor(i.agent, in.WatPath)
	}
	if err := i.config.Reconcile(&file, managed, nil); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return writeConfig(path, file, in)
}

func readConfig(path string, in Call) (hooks.JSONObject, error) {
	var file hooks.JSONObject
	data, err := in.ReadFile(path)
	if err != nil {
		return file, fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return file, fmt.Errorf("parse %s: %w", path, err)
	}
	return file, nil
}

func configAbsent(path string, in Call) (bool, error) {
	_, err := in.Stat(path)
	if err == nil {
		return false, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return true, nil
	}
	return false, fmt.Errorf("stat %s: %w", path, err)
}

func writeConfig(path string, file hooks.JSONObject, in Call) error {
	compact, err := file.MarshalJSON()
	if err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	var out bytes.Buffer
	if err := json.Indent(&out, compact, "", "  "); err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	out.WriteByte('\n')
	if err := in.WriteFile(path, out.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
