package installcmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	sdkclaude "github.com/sviatsviatsviat/wat/internal/hookapis/claude"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	sdkcopilot "github.com/sviatsviatsviat/wat/internal/hookapis/copilot"
	sdkcursor "github.com/sviatsviatsviat/wat/internal/hookapis/cursor"
)

const (
	hooksKey = "hooks"
)

type agentPlan struct {
	Claude  bool
	Copilot bool
	Cursor  bool
}

func parseAgentPlan(s string) (agentPlan, error) {
	switch strings.TrimSpace(strings.ToLower(s)) {
	case "", "all":
		return agentPlan{Claude: true, Copilot: true, Cursor: true}, nil
	case "claude":
		return agentPlan{Claude: true}, nil
	case "copilot":
		return agentPlan{Copilot: true}, nil
	case "cursor":
		return agentPlan{Cursor: true}, nil
	default:
		return agentPlan{}, fmt.Errorf("unknown agent %q (want claude, copilot, cursor, or all)", s)
	}
}

type config struct {
	Root    string
	Hooks   []common.Hook
	Agents  agentPlan
	WatPath string
}

func install(cfg config, deps Deps) error {
	watAbs, err := resolveWatPath(cfg.WatPath, deps)
	if err != nil {
		return err
	}

	events := shared.HookEvents(cfg.Hooks)
	if cfg.Agents.Claude {
		if err := installClaude(cfg.Root, watAbs, events[sdkclaude.Dialect], deps); err != nil {
			return err
		}
	}
	if cfg.Agents.Copilot {
		if err := installFlat(cfg.Root, sdkcopilot.Dialect, watAbs, events[sdkcopilot.Dialect], deps); err != nil {
			return err
		}
	}
	if cfg.Agents.Cursor {
		if err := installFlat(cfg.Root, sdkcursor.Dialect, watAbs, events[sdkcursor.Dialect], deps); err != nil {
			return err
		}
	}

	return nil
}

func resolveWatPath(flagValue string, deps Deps) (string, error) {
	if strings.TrimSpace(flagValue) != "" {
		abs, err := filepath.Abs(flagValue)
		if err == nil {
			return abs, nil
		}
		return flagValue, nil
	}
	p, err := deps.LookPath("wat")
	if err != nil {
		return "", fmt.Errorf("resolve wat executable: %w", err)
	}
	abs, err := filepath.Abs(p)
	if err == nil {
		return abs, nil
	}
	return p, nil
}

func readConfig(path string, events []string, deps Deps) (file shared.JSONObject, skip bool, err error) {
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

func writeHooks(path string, file shared.JSONObject, hooks any, deps Deps) error {
	if err := file.Set(hooksKey, hooks); err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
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

const handlerTypeCommand = "command"
