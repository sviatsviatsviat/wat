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

	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookconfig"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hostconfig/claude"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/paths"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	sdkclaude "github.com/sviatsviatsviat/wat/internal/hookapis/claude"
	sdkcopilot "github.com/sviatsviatsviat/wat/internal/hookapis/copilot"
	sdkcursor "github.com/sviatsviatsviat/wat/internal/hookapis/cursor"
)

const (
	handlerTypeCommand = "command"
	hooksKey           = "hooks"
	versionKey         = "version"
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
	Modules []modules.Module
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

	watAbs, err := resolveWatPath(cfg.WatPath, deps)
	if err != nil {
		return err
	}

	if cfg.Agents.Claude {
		if err := installClaude(root, watAbs, loaded.Events(sdkclaude.Dialect), deps); err != nil {
			return err
		}
	}
	if cfg.Agents.Copilot {
		if err := installFlat(root, sdkcopilot.Dialect, watAbs, loaded.Events(sdkcopilot.Dialect), deps); err != nil {
			return err
		}
	}
	if cfg.Agents.Cursor {
		if err := installFlat(root, sdkcursor.Dialect, watAbs, loaded.Events(sdkcursor.Dialect), deps); err != nil {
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
	file, skip, err := readConfig(path, events, deps)
	if err != nil || skip {
		return err
	}
	var hooks map[string][]claude.MatcherGroup
	if err := file.Get(hooksKey, &hooks); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	if hooks == nil {
		hooks = map[string][]claude.MatcherGroup{}
	}

	for event, groups := range hooks {
		groups = removeClaudeManagedGroups(groups, sdkclaude.Dialect, watAbs)
		if len(groups) == 0 {
			delete(hooks, event)
			continue
		}
		hooks[event] = groups
	}
	for _, event := range events {
		cmd := WatHookCommand(watAbs, sdkclaude.Dialect, event)
		hooks[event] = UpsertClaudeGroups(hooks[event], cmd, sdkclaude.Dialect, event, watAbs)
	}

	return writeHooks(path, file, hooks, deps)
}

func removeClaudeManagedGroups(groups []claude.MatcherGroup, agent, watAbs string) []claude.MatcherGroup {
	var out []claude.MatcherGroup
	for _, group := range groups {
		var kept []json.RawMessage
		for _, raw := range group.Hooks {
			handler, err := hookconfig.ParseHandler[claude.Handler](raw)
			if err != nil || (handler.Type != "" && handler.Type != handlerTypeCommand) ||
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
			if h.Type == "" || h.Type == handlerTypeCommand {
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
			raw, _ := hookconfig.MarshalHandler(claude.Handler{Type: handlerTypeCommand, Command: cmd})
			out[i].Hooks = append(out[i].Hooks, raw)
			added = true
			break
		}
	}
	if !added {
		raw, _ := hookconfig.MarshalHandler(claude.Handler{Type: handlerTypeCommand, Command: cmd})
		out = append(out, claude.MatcherGroup{Hooks: []json.RawMessage{raw}})
	}
	return out
}

// installFlat reconciles a Copilot or Cursor hooks.json, whose events map
// straight to handlers.
func installFlat(root, agent, watAbs string, events []string, deps Deps) error {
	path := paths.ConfigPath(agent, root)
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
	reconcileFlatHookEvents(hooks, agent, watAbs, events, hookconfig.ParseFlatCommand, marshalFlatCommand)
	return writeHooks(path, file, hooks, deps)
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
