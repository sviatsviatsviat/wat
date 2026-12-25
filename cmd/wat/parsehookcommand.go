package main

import (
	"io"
	"slices"
	"strings"

	"github.com/alecthomas/kong"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookcmd"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func parseHookCommand(command string) (hooks.HookCommand, bool) {
	fields := splitCommandFields(command)
	if len(fields) == 0 {
		return hooks.HookCommand{}, false
	}
	// Kong parses the flags of wat hook as it does when the agent runs the command.
	var parsed struct {
		Hook hookcmd.Cmd `cmd:""`
	}
	// Releases up to v0.10.0 had this flag, so an entry to remove can hold it.
	args := slices.DeleteFunc(fields[1:], func(arg string) bool { return arg == "--fail-closed" })
	parser := kong.Must(&parsed, kong.NoDefaultHelp(), kong.Writers(io.Discard, io.Discard))
	if _, err := parser.Parse(args); err != nil {
		return hooks.HookCommand{}, false
	}
	agent, event := parsed.Hook.Agent, parsed.Hook.Event
	return hooks.HookCommand{Program: fields[0], Agent: agent, Event: event}, agent != "" && event != ""
}

func splitCommandFields(command string) []string {
	// Kong parses split arguments only; quotes follow a POSIX shell.
	var fields []string
	var b strings.Builder
	var quote byte
	for i := 0; i < len(command); i++ {
		c := command[i]
		switch {
		case quote == '"' && c == '\\' && i+1 < len(command) && strings.IndexByte("\"\\$`", command[i+1]) >= 0:
			i++
			b.WriteByte(command[i])
		case quote != 0 && c == quote:
			quote = 0
		case quote != 0:
			b.WriteByte(c)
		case c == '"' || c == '\'':
			quote = c
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			if b.Len() > 0 {
				fields = append(fields, b.String())
				b.Reset()
			}
		default:
			b.WriteByte(c)
		}
	}
	if b.Len() > 0 {
		fields = append(fields, b.String())
	}
	return fields
}
