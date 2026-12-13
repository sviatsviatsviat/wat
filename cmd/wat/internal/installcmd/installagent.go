package installcmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

func installAgent(root string, agent common.Agent, watAbs string, events []string, deps Deps) error {
	path := filepath.Join(root, agent.Config.Path())
	file, skip, err := readConfig(path, events, deps)
	if err != nil || skip {
		return err
	}
	commands := make(map[string]string, len(events))
	for _, event := range events {
		commands[event] = common.WatHookCommand(watAbs, agent.Name, event)
	}
	managed := func(command string) bool { return common.IsWatManagedAgentCommand(command, agent.Name, watAbs) }
	if err := agent.Config.Reconcile(&file, managed, commands); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return writeConfig(path, file, deps)
}

func readConfig(path string, events []string, deps Deps) (file common.JSONObject, skip bool, err error) {
	if len(events) == 0 {
		absent, err := configAbsent(path, deps)
		if err != nil || absent {
			return file, absent, err
		}
	}
	err = shared.ReadHookFile(path, &file, deps.ReadFile)
	return file, false, err
}

func configAbsent(path string, deps Deps) (bool, error) {
	_, err := deps.Stat(path)
	if err == nil {
		return false, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return true, nil
	}
	return false, fmt.Errorf("stat %s: %w", path, err)
}

func writeConfig(path string, file common.JSONObject, deps Deps) error {
	compact, err := file.MarshalJSON()
	if err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	var out bytes.Buffer
	if err := json.Indent(&out, compact, "", "  "); err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	out.WriteByte('\n')
	if err := deps.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	if err := deps.WriteFile(path, out.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
