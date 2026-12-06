package installcfg

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookconfig"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hostconfig/claude"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hostconfig/copilot"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hostconfig/cursor"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/paths"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	sdkclaude "github.com/sviatsviatsviat/wat/internal/agent/claude"
	sdkcopilot "github.com/sviatsviatsviat/wat/internal/agent/copilot"
	sdkcursor "github.com/sviatsviatsviat/wat/internal/agent/cursor"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/run"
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
	// Agents selects the agent configs to reconcile.
	Agents AgentPlan
	// WatPath is the wat executable the installed commands name; empty
	// resolves wat from PATH.
	WatPath string
	// Modules is every module wat knows. Install registers the native events
	// of the hooks of those the repository enables.
	Modules []module.Module
}

// Deps holds injectable dependencies for Install.
type Deps struct {
	Getwd     func() (string, error)
	Getenv    func(string) string
	Stat      func(string) (os.FileInfo, error)
	ReadDir   func(string) ([]os.DirEntry, error)
	ReadFile  func(string) ([]byte, error)
	MkdirAll  func(string, os.FileMode) error
	WriteFile func(string, []byte, os.FileMode) error
	LookPath  func(string) (string, error)
}

// DefaultDeps returns production dependencies backed by the OS.
func DefaultDeps() Deps {
	return Deps{
		Getwd:     os.Getwd,
		Getenv:    os.Getenv,
		Stat:      os.Stat,
		ReadDir:   os.ReadDir,
		ReadFile:  os.ReadFile,
		MkdirAll:  os.MkdirAll,
		WriteFile: os.WriteFile,
		LookPath:  exec.LookPath,
	}
}

// Install writes or merges wat-managed hook config entries for the selected
// agents. The events come from the hooks of the modules that the repository's
// .wat/ configuration enables; a configuration error is returned unchanged
// and nothing is written.
func Install(cfg Config, deps Deps) error {
	root, err := project.ResolveRoot(project.Deps{Getenv: deps.Getenv, Getwd: deps.Getwd, Stat: deps.Stat})
	if err != nil {
		return err
	}
	loaded, err := config.Load(project.Dir(root), cfg.Modules, config.Deps{ReadDir: deps.ReadDir, ReadFile: deps.ReadFile})
	if err != nil {
		return err
	}
	manifest := run.Inspect(loaded.Hooks()...)

	watAbs, err := resolveWatPath(cfg.WatPath, deps)
	if err != nil {
		return err
	}

	if cfg.Agents.Claude {
		if err := installClaude(root, watAbs, manifest.EventsFor(sdkclaude.Dialect), deps); err != nil {
			return err
		}
	}
	if cfg.Agents.Copilot {
		if err := installCopilot(root, watAbs, manifest.EventsFor(sdkcopilot.Dialect), deps); err != nil {
			return err
		}
	}
	if cfg.Agents.Cursor {
		if err := installCursor(root, watAbs, manifest.EventsFor(sdkcursor.Dialect), deps); err != nil {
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

func installClaude(root, watAbs string, events []string, deps Deps) error {
	path := paths.ConfigPath(sdkclaude.Dialect, root)
	if len(events) == 0 {
		absent, err := configAbsent(path, deps)
		if err != nil || absent {
			return err
		}
	}
	settings := claude.Settings{Hooks: map[string][]claude.MatcherGroup{}}

	if err := readJSON(path, &settings, deps); err != nil {
		return err
	}
	if settings.Hooks == nil {
		settings.Hooks = map[string][]claude.MatcherGroup{}
	}

	for event, groups := range settings.Hooks {
		groups = removeClaudeManagedGroups(groups, sdkclaude.Dialect, watAbs)
		if len(groups) == 0 {
			delete(settings.Hooks, event)
			continue
		}
		settings.Hooks[event] = groups
	}
	for _, event := range events {
		cmd := WatHookCommand(watAbs, sdkclaude.Dialect, event)
		settings.Hooks[event] = UpsertClaudeGroups(settings.Hooks[event], cmd, sdkclaude.Dialect, event, watAbs)
	}

	return writeJSON(path, settings, deps)
}

func removeClaudeManagedGroups(groups []claude.MatcherGroup, agent, watAbs string) []claude.MatcherGroup {
	var out []claude.MatcherGroup
	for _, group := range groups {
		var kept []json.RawMessage
		for _, raw := range group.Hooks {
			handler, err := hookconfig.ParseHandler[claude.Handler](raw)
			if err != nil || (handler.Type != "" && handler.Type != "command") ||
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
			if h.Type == "" || h.Type == "command" {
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
			raw, _ := hookconfig.MarshalHandler(claude.Handler{Type: "command", Command: cmd})
			out[i].Hooks = append(out[i].Hooks, raw)
			added = true
			break
		}
	}
	if !added {
		raw, _ := hookconfig.MarshalHandler(claude.Handler{Type: "command", Command: cmd})
		out = append(out, claude.MatcherGroup{Hooks: []json.RawMessage{raw}})
	}
	return out
}

func installCopilot(root, watAbs string, events []string, deps Deps) error {
	path := paths.ConfigPath(sdkcopilot.Dialect, root)
	if len(events) == 0 {
		absent, err := configAbsent(path, deps)
		if err != nil || absent {
			return err
		}
	}
	f := copilot.File{Version: 1, Hooks: map[string][]json.RawMessage{}}
	if err := readJSON(path, &f, deps); err != nil {
		return err
	}
	initFlatHooksFile(&f.Hooks, &f.Version)
	reconcileFlatHookEvents(f.Hooks, sdkcopilot.Dialect, watAbs, events, copilot.ParseFlatCommand, marshalCopilotCommand)
	return writeJSON(path, f, deps)
}

func installCursor(root, watAbs string, events []string, deps Deps) error {
	path := paths.ConfigPath(sdkcursor.Dialect, root)
	if len(events) == 0 {
		absent, err := configAbsent(path, deps)
		if err != nil || absent {
			return err
		}
	}
	f := cursor.File{Version: 1, Hooks: map[string][]json.RawMessage{}}
	if err := readJSON(path, &f, deps); err != nil {
		return err
	}
	initFlatHooksFile(&f.Hooks, &f.Version)
	reconcileFlatHookEvents(f.Hooks, sdkcursor.Dialect, watAbs, events, cursor.ParseFlatCommand, marshalCursorCommand)
	return writeJSON(path, f, deps)
}

func initFlatHooksFile(hooks *map[string][]json.RawMessage, version *int) {
	if *hooks == nil {
		*hooks = map[string][]json.RawMessage{}
	}
	if *version == 0 {
		*version = 1
	}
}

func reconcileFlatHookEvents(hooks map[string][]json.RawMessage, agent, watAbs string, events []string, parseCommand func(json.RawMessage) (string, bool), marshalCommand func(string) json.RawMessage) {
	for event, handlers := range hooks {
		var kept []json.RawMessage
		for _, raw := range handlers {
			command, ok := parseCommand(raw)
			if ok && IsWatManagedAgentCommand(command, agent, watAbs) {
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
		cmd := WatHookCommand(watAbs, agent, event)
		hooks[event] = UpsertFlatHandlers(hooks[event], cmd, agent, event, watAbs, parseCommand, marshalCommand)
	}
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

func marshalCopilotCommand(cmd string) json.RawMessage {
	raw, _ := copilot.MarshalFlatCommand(cmd)
	return raw
}

func marshalCursorCommand(cmd string) json.RawMessage {
	raw, _ := cursor.MarshalFlatCommand(cmd)
	return raw
}

func readJSON(path string, dest any, deps Deps) error {
	data, err := deps.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}

func writeJSON(path string, v any, deps Deps) error {
	if err := deps.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	out = append(out, '\n')
	if err := deps.WriteFile(path, out, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// UpsertFlatHandlers removes wat-managed handlers and appends a new command handler.
func UpsertFlatHandlers(existing []json.RawMessage, cmd, agent, event, watAbs string, getCommand func(json.RawMessage) (string, bool), makeHandler func(string) json.RawMessage) []json.RawMessage {
	var out []json.RawMessage
	for _, raw := range existing {
		c, ok := getCommand(raw)
		if ok && IsWatManagedCommand(c, agent, event, watAbs) {
			continue
		}
		out = append(out, raw)
	}
	out = append(out, makeHandler(cmd))
	return out
}
