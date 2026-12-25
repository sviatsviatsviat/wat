package doctor

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Doctor is an agent's handler for wat doctor: it checks the wat hook entries of
// the agent's config file.
type Doctor struct {
	// Agent is the agent in --agent flags, Targets and installed commands.
	Agent string
	// Config reads the agent's hook config file.
	Config hooks.HookConfig
	// Settings reports the settings of the file that keep hooks from running. It
	// is asked only when a hook targets the agent. Nil reports none.
	Settings func(file hooks.JSONObject) []Diagnosis
}

// Diagnose returns the diagnoses for the agent's config file, with the agent as
// their Subject. A missing file is a diagnosis only when a hook targets the agent.
func (d Doctor) Diagnose(in Installation) []Diagnosis {
	diagnoses := d.checkHookFile(in, hooks.TargetEvents(in.Hooks))
	for i := range diagnoses {
		diagnoses[i].Subject = d.Agent
	}
	return diagnoses
}

func (d Doctor) checkHookFile(in Installation, events []string) []Diagnosis {
	var file hooks.JSONObject
	data, err := in.ReadFile(filepath.Join(in.Root, d.Config.Path))
	if errors.Is(err, os.ErrNotExist) {
		if len(events) == 0 {
			return nil
		}
		return []Diagnosis{{Level: Warn, Message: "hook config file missing: " + d.Config.Path, Fix: d.reinstall()}}
	}
	if err != nil {
		// wat install reads the same file, so it cannot repair this.
		return []Diagnosis{{Level: Fail, Message: err.Error(), Fix: fmt.Sprintf("make %s a readable file", d.Config.Path)}}
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return []Diagnosis{d.unreadable(err)}
	}
	diagnoses := d.checkHookEntries(file, events, in)
	if d.Settings != nil && len(events) > 0 {
		diagnoses = append(diagnoses, d.Settings(file)...)
	}
	return diagnoses
}

func (d Doctor) checkHookEntries(file hooks.JSONObject, events []string, in Installation) []Diagnosis {
	all, err := d.Config.Commands(file)
	if err != nil {
		return []Diagnosis{d.unreadable(err)}
	}
	commands := slices.DeleteFunc(all, func(c hooks.InstalledCommand) bool { return !mentionsWatCommand(c.Command) })

	var diagnoses []Diagnosis
	for _, entry := range commands {
		diagnoses = append(diagnoses, d.checkInstalledEntry(entry, events, in)...)
	}
	for _, event := range events {
		diagnoses = append(diagnoses, d.checkExpectedEvent(event, commands, in)...)
	}
	if len(diagnoses) == 0 && len(events) > 0 {
		diagnoses = append(diagnoses, Diagnosis{Level: Pass, Message: fmt.Sprintf("%d hook entries present", len(events))})
	}
	return diagnoses
}

func (d Doctor) checkInstalledEntry(entry hooks.InstalledCommand, events []string, in Installation) []Diagnosis {
	const editFix = "re-run wat install or fix the command in the config file"
	c, ok := in.ParseHookCommand(entry.Command)
	if !ok {
		line, _, _ := strings.Cut(entry.Command, "\n")
		return []Diagnosis{{Level: Fail, Message: "invalid wat hook command in config: " + line, Fix: editFix}}
	}
	if c.Agent != d.Agent {
		return []Diagnosis{{Level: Fail, Message: fmt.Sprintf("hooks[%q] has --agent %q", entry.Event, c.Agent), Fix: editFix}}
	}

	var diagnoses []Diagnosis
	if c.Event != entry.Event {
		diagnoses = append(diagnoses, Diagnosis{Level: Warn, Message: fmt.Sprintf("hooks[%q] has --event %q", entry.Event, c.Event), Fix: d.reinstall()})
	}
	// A stale entry: no enabled hook targets its event any more.
	if c.ManagedFor(d.Agent, in.WatPath) && !slices.Contains(events, c.Event) {
		diagnoses = append(diagnoses, Diagnosis{Level: Fail, Message: fmt.Sprintf("unregistered --event %q is still installed", c.Event), Fix: d.reinstall()})
	}
	return diagnoses
}

func (d Doctor) checkExpectedEvent(event string, commands []hooks.InstalledCommand, in Installation) []Diagnosis {
	count := 0
	for _, entry := range commands {
		if c, ok := in.ParseHookCommand(entry.Command); ok && c.Event == event && c.ManagedFor(d.Agent, in.WatPath) {
			count++
		}
	}
	switch count {
	case 0:
		return []Diagnosis{{Level: Warn, Message: "missing hook entry for " + event, Fix: d.reinstall()}}
	case 1:
		return nil
	default:
		return []Diagnosis{{Level: Fail, Message: "duplicate wat-managed entries for " + event, Fix: d.reinstall()}}
	}
}

func (d Doctor) unreadable(err error) Diagnosis {
	return Diagnosis{Level: Fail, Message: fmt.Sprintf("cannot read %s: %v", d.Config.Path, err), Fix: d.reinstall()}
}

func (d Doctor) reinstall() string {
	return "run wat install --agent " + d.Agent
}

func mentionsWatCommand(command string) bool {
	// A cheap filter: ParseHookCommand decides whether a candidate is valid.
	return strings.Contains(command, hooks.HookSubcommand+" --agent ")
}
