package common

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Doctor is an agent's handler for wat doctor: it checks the wat hook entries of
// the agent's config file.
type Doctor struct {
	// Agent is the agent in --agent flags, Targets and installed commands.
	Agent string
	// Config reads the agent's hook config file.
	Config HookConfig
	// Settings reports the settings of the file that keep hooks from running. Nil
	// reports none.
	Settings func(file JSONObject) []Finding
}

// Diagnose returns the findings for the agent's config file, with the agent as
// their Subject. A missing file is a finding only when a hook targets the agent.
func (d Doctor) Diagnose(in Installation) []Finding {
	findings := d.checkHookFile(in, HookEvents(in.Hooks)[d.Agent])
	for i := range findings {
		findings[i].Subject = d.Agent
	}
	return findings
}

func (d Doctor) checkHookFile(in Installation, events []string) []Finding {
	var file JSONObject
	data, err := in.ReadFile(filepath.Join(in.Root, d.Config.Path()))
	if errors.Is(err, os.ErrNotExist) {
		if len(events) == 0 {
			return nil
		}
		return []Finding{{Level: Warn, Message: "hook config file missing: " + d.Config.Path(), Fix: d.reinstall()}}
	}
	if err != nil {
		// wat install reads the same file, so it cannot repair this.
		return []Finding{{Level: Fail, Message: err.Error(), Fix: fmt.Sprintf("make %s a readable file", d.Config.Path())}}
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return []Finding{d.unreadable(err)}
	}
	findings := d.checkHookEntries(file, events, in.WatPath)
	if d.Settings != nil {
		findings = append(findings, d.Settings(file)...)
	}
	return findings
}

func (d Doctor) checkHookEntries(file JSONObject, events []string, watPath string) []Finding {
	all, err := d.Config.Commands(file)
	if err != nil {
		return []Finding{d.unreadable(err)}
	}
	commands := slices.DeleteFunc(all, func(c InstalledCommand) bool { return !mentionsWatCommand(c.Command) })

	var findings []Finding
	for _, entry := range commands {
		findings = append(findings, d.checkInstalledEntry(entry, events, watPath)...)
	}
	for _, event := range events {
		findings = append(findings, d.checkExpectedEvent(event, commands, watPath)...)
	}
	if len(findings) == 0 && len(events) > 0 {
		findings = append(findings, Finding{Level: Pass, Message: fmt.Sprintf("%d hook entries present", len(events))})
	}
	return findings
}

func (d Doctor) checkInstalledEntry(entry InstalledCommand, events []string, watPath string) []Finding {
	const editFix = "re-run wat install or fix the command in the config file"
	agent, event, ok := parseWatFlags(entry.Command)
	if !ok {
		line, _, _ := strings.Cut(entry.Command, "\n")
		return []Finding{{Level: Fail, Message: "invalid wat hook command in config: " + line, Fix: editFix}}
	}
	if agent != d.Agent {
		return []Finding{{Level: Fail, Message: fmt.Sprintf("hooks[%q] has --agent %q", entry.Event, agent), Fix: editFix}}
	}

	var findings []Finding
	if event != entry.Event {
		findings = append(findings, Finding{Level: Warn, Message: fmt.Sprintf("hooks[%q] has --event %q", entry.Event, event), Fix: d.reinstall()})
	}
	// A stale entry: no enabled hook targets its event any more.
	if IsWatManagedAgentCommand(entry.Command, d.Agent, watPath) && !slices.Contains(events, event) {
		findings = append(findings, Finding{Level: Fail, Message: fmt.Sprintf("unregistered --event %q is still installed", event), Fix: d.reinstall()})
	}
	return findings
}

func (d Doctor) checkExpectedEvent(event string, commands []InstalledCommand, watPath string) []Finding {
	count := 0
	for _, entry := range commands {
		if isWatManagedCommand(entry.Command, d.Agent, event, watPath) {
			count++
		}
	}
	switch count {
	case 0:
		return []Finding{{Level: Warn, Message: "missing hook entry for " + event, Fix: d.reinstall()}}
	case 1:
		return nil
	default:
		return []Finding{{Level: Fail, Message: "duplicate wat-managed entries for " + event, Fix: d.reinstall()}}
	}
}

func (d Doctor) unreadable(err error) Finding {
	return Finding{Level: Fail, Message: fmt.Sprintf("cannot read %s: %v", d.Config.Path(), err), Fix: d.reinstall()}
}

func (d Doctor) reinstall() string {
	return "run wat install --agent " + d.Agent
}

func isWatManagedCommand(command, agent, event, watAbs string) bool {
	// Any other entry, however it mentions wat, is foreign and left untouched.
	parsedAgent, parsedEvent, ok := parseWatFlags(command)
	if !ok || parsedAgent != agent || parsedEvent != event {
		return false
	}
	return isWatHookCommand(command, watAbs)
}

func mentionsWatCommand(command string) bool {
	// A cheap filter: parseWatFlags and the isWatManaged functions decide
	// whether a candidate is valid.
	return strings.Contains(command, hookCommand+" --agent ")
}
