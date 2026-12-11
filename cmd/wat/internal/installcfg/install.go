package installcfg

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookconfig"
	sdkclaude "github.com/sviatsviatsviat/wat/internal/hookapis/claude"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	sdkcopilot "github.com/sviatsviatsviat/wat/internal/hookapis/copilot"
	sdkcursor "github.com/sviatsviatsviat/wat/internal/hookapis/cursor"
)

const (
	hooksKey = "hooks"
)

// AgentPlan selects which agent configs to install.
type AgentPlan struct {
	Claude  bool
	Copilot bool
	Cursor  bool
}

// ParseAgentPlan parses the --agent flag value for wat install.
func ParseAgentPlan(s string) (AgentPlan, error) {
	switch strings.TrimSpace(strings.ToLower(s)) {
	case "", "all":
		return AgentPlan{Claude: true, Copilot: true, Cursor: true}, nil
	case "claude":
		return AgentPlan{Claude: true}, nil
	case "copilot":
		return AgentPlan{Copilot: true}, nil
	case "cursor":
		return AgentPlan{Cursor: true}, nil
	default:
		return AgentPlan{}, fmt.Errorf("unknown agent %q (want claude, copilot, cursor, or all)", s)
	}
}

// Config holds options for Install.
type Config struct {
	// Root is the absolute path of the directory containing .wat.json.
	Root string
	// Hooks are the enabled hooks that supply the expected native events.
	// Nil means no managed entries should be installed.
	Hooks []common.Hook
	// Agents selects the agent configs to reconcile.
	Agents AgentPlan
	// WatPath is the wat executable the installed commands name; empty
	// resolves wat from PATH.
	WatPath string
}

// Deps holds injectable dependencies for Install.
type Deps struct {
	Stat      func(string) (os.FileInfo, error)
	ReadFile  func(string) ([]byte, error)
	MkdirAll  func(string, os.FileMode) error
	WriteFile func(string, []byte, os.FileMode) error
	LookPath  func(string) (string, error)
}

// DefaultDeps returns production dependencies backed by the OS.
func DefaultDeps() Deps {
	return Deps{
		Stat:      os.Stat,
		ReadFile:  os.ReadFile,
		MkdirAll:  os.MkdirAll,
		WriteFile: os.WriteFile,
		LookPath:  exec.LookPath,
	}
}

// Install writes or merges wat-managed hook config entries for the selected
// agents, using the native events that cfg.Hooks target. Existing
// wat-managed entries for other events are removed.
func Install(cfg Config, deps Deps) error {
	watAbs, err := resolveWatPath(cfg.WatPath, deps)
	if err != nil {
		return err
	}

	events := hookconfig.Events(cfg.Hooks)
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

// readConfig reads the agent config at path. skip reports that there is neither
// a config to clean up nor an event to install, so no file is to be created.
func readConfig(path string, events []string, deps Deps) (file hookconfig.Object, skip bool, err error) {
	if len(events) == 0 {
		absent, err := configAbsent(path, deps)
		if err != nil || absent {
			return file, absent, err
		}
	}
	err = hookconfig.ReadFile(path, &file, deps.ReadFile)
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

func marshalFlatCommand(cmd string) json.RawMessage {
	raw, _ := hookconfig.MarshalFlatCommand(cmd)
	return raw
}

// writeHooks writes file with its hooks key set to hooks.
func writeHooks(path string, file hookconfig.Object, hooks any, deps Deps) error {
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
