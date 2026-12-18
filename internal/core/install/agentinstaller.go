package install

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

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
	events := hooks.TargetEvents(in.GetHooks(i.agent))
	path := filepath.Join(in.Root, i.config.Path)
	file, skip, err := readConfig(path, events, in)
	if err != nil || skip {
		return err
	}
	commands := make(map[string]string, len(events))
	for _, event := range events {
		commands[event] = watHookCommand(in.WatPath, i.agent, event)
	}
	managed := func(command string) bool {
		c, ok := in.ParseHookCommand(command)
		return ok && c.ManagedFor(i.agent, in.WatPath)
	}
	if err := i.config.Reconcile(&file, managed, commands); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return writeConfig(path, file, in)
}

func readConfig(path string, events []string, in Call) (file hooks.JSONObject, skip bool, err error) {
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
	if err := in.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	if err := in.WriteFile(path, out.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func watHookCommand(watPath, agent, event string) string {
	program := watPath
	// A path is quoted so that host shells invoke the binary literally; a bare
	// name stays as typed, for the shell to look up on PATH.
	if strings.ContainsAny(watPath, `/\`) {
		program = quoteShellArg(watPath)
	}
	return fmt.Sprintf("%s %s --agent %s --event %s", program, hooks.HookSubcommand, agent, event)
}

func quoteShellArg(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\', '"', '$', '`':
			b.WriteByte('\\')
		}
		b.WriteByte(s[i])
	}
	b.WriteByte('"')
	return b.String()
}
