package installcfg

import (
	"path/filepath"
	"strings"
)

// ParseWatFlags extracts --agent and --event from a wat hook shell command.
func ParseWatFlags(command string) (agent, event string, ok bool) {
	fields := splitCommandFields(command)
	for i := 0; i < len(fields)-1; i++ {
		switch fields[i] {
		case "--agent":
			agent = fields[i+1]
		case "--event":
			event = fields[i+1]
		}
	}
	return agent, event, agent != "" && event != ""
}

// IsWatManagedCommand reports whether command is a wat-managed hook entry for
// agent and event; any other entry, however it mentions wat, is foreign and
// left untouched.
func IsWatManagedCommand(command, agent, event, watAbs string) bool {
	parsedAgent, parsedEvent, ok := ParseWatFlags(command)
	if !ok || parsedAgent != agent || parsedEvent != event {
		return false
	}
	return isWatHookCommand(command, watAbs)
}

// IsWatManagedAgentCommand reports whether command is a wat-managed hook entry
// for agent, regardless of its native event.
func IsWatManagedAgentCommand(command, agent, watAbs string) bool {
	parsedAgent, _, ok := ParseWatFlags(command)
	if !ok || parsedAgent != agent {
		return false
	}
	return isWatHookCommand(command, watAbs)
}

func isWatHookCommand(command, watAbs string) bool {
	fields := splitCommandFields(strings.TrimSpace(command))
	if len(fields) != 6 || fields[1] != hookCommand {
		return false
	}
	program := fields[0]
	watAbs = strings.TrimSpace(watAbs)
	if program == watAbs {
		return true
	}
	base := strings.TrimSuffix(strings.ToLower(commandBaseName(program)), ".exe")
	return base == "wat"
}

const hookCommand = "hook"

// MentionsWatCommand reports whether command looks like an entry that wat
// install writes, "<wat> hook --agent ...". It is a
// cheap filter for finding candidates; ParseWatFlags and the IsWatManaged
// functions decide whether a candidate is valid.
func MentionsWatCommand(command string) bool {
	return strings.Contains(command, hookCommand+" --agent ")
}

// commandBaseName returns the final path element, treating both / and \ as
// separators so Windows install commands parse correctly on any GOOS.
func commandBaseName(program string) string {
	program = strings.ReplaceAll(program, "\\", "/")
	return filepath.Base(program)
}

// splitCommandFields splits a shell-like command into arguments, honoring
// simple single- and double-quoted segments used by wat install.
func splitCommandFields(command string) []string {
	var fields []string
	var b strings.Builder
	inQuote := false
	var quote byte

	flush := func() {
		if b.Len() == 0 {
			return
		}
		fields = append(fields, b.String())
		b.Reset()
	}

	for i := 0; i < len(command); i++ {
		c := command[i]
		if inQuote {
			if c == quote {
				inQuote = false
				continue
			}
			if c == '\\' && quote == '"' && i+1 < len(command) {
				next := command[i+1]
				switch next {
				case '"', '\\', '$', '`':
					b.WriteByte(next)
					i++
					continue
				}
			}
			b.WriteByte(c)
			continue
		}
		switch c {
		case ' ', '\t', '\n', '\r':
			flush()
		case '"', '\'':
			inQuote = true
			quote = c
		default:
			b.WriteByte(c)
		}
	}
	flush()
	return fields
}
