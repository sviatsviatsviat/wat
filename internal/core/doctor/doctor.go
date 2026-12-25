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

// Doctor is an agent's handler for wat doctor: it reports the wat hook entries
// that remain in the agent's config file, since no hook of wat is installed.
type Doctor struct {
	// Agent is the agent in --agent flags and installed commands.
	Agent string
	// Config reads the agent's hook config file.
	Config hooks.HookConfig
}

// Diagnose returns the diagnoses for the agent's config file, with the agent as
// their Subject. A missing file is no diagnosis.
func (d Doctor) Diagnose(in Installation) []Diagnosis {
	diagnoses := d.checkHookFile(in)
	for i := range diagnoses {
		diagnoses[i].Subject = d.Agent
	}
	return diagnoses
}

func (d Doctor) checkHookFile(in Installation) []Diagnosis {
	var file hooks.JSONObject
	data, err := in.ReadFile(filepath.Join(in.Root, d.Config.Path))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		// wat install reads the same file, so it cannot repair this.
		return []Diagnosis{{Level: Fail, Message: err.Error(), Fix: fmt.Sprintf("make %s a readable file", d.Config.Path)}}
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return []Diagnosis{d.unreadable(err)}
	}
	return d.checkHookEntries(file, in)
}

func (d Doctor) checkHookEntries(file hooks.JSONObject, in Installation) []Diagnosis {
	all, err := d.Config.Commands(file)
	if err != nil {
		return []Diagnosis{d.unreadable(err)}
	}
	commands := slices.DeleteFunc(all, func(c hooks.InstalledCommand) bool { return !mentionsWatCommand(c.Command) })

	var diagnoses []Diagnosis
	for _, entry := range commands {
		diagnoses = append(diagnoses, d.checkInstalledEntry(entry, in)...)
	}
	return diagnoses
}

func (d Doctor) checkInstalledEntry(entry hooks.InstalledCommand, in Installation) []Diagnosis {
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
	// A stale entry: wat installs no hook, so every entry it manages is a leftover.
	if c.ManagedFor(d.Agent, in.WatPath) {
		diagnoses = append(diagnoses, Diagnosis{Level: Fail, Message: fmt.Sprintf("unregistered --event %q is still installed", c.Event), Fix: d.reinstall()})
	}
	return diagnoses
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
