package main

import (
	"errors"
	"fmt"

	"github.com/alecthomas/kong"
)

// rootDescription is what "wat --help" says about the CLI as a whole.
const rootDescription = `wat — repository checks and agent hooks for Claude Code, GitHub Copilot and Cursor.

Commands that need a project search upward from the current directory for a .wat/ directory, which holds one <module>.toml file per enabled module. WAT_PROJECT_DIR names the directory that contains .wat/ and skips the search.

Exit codes:

	0  success, or a wat check with no findings
	1  invalid usage, a hook runtime or protocol error, a wat hook
	   that cannot load .wat/, or a wat check with findings
	2  a wat hook --fail-closed failure for Claude Code or Cursor,
	   or a host denial that uses exit 2
	3  runtime failure: no project, failed install, missing version
	   build info, invalid .wat/ configuration, or a wat check
	   whose check returned an error
	4  at least one wat doctor check failed`

// command is the struct of a subcommand, whose fields Kong fills with the flags
// and arguments.
type command interface {
	run() int
}

var subcommands = []struct {
	name    string
	summary string
	// long is what "wat <name> --help" prints below the summary.
	long   string
	newCmd func() command
}{
	{
		name: "init", newCmd: newInitCmd,
		summary: "create .wat/ with a config file for every module",
		long: `Create the .wat/ directory under the optional path (default: current working directory) and, for
every module compiled into wat, a .wat/<module>.toml that enables all of the module's checks and
hooks, each with its summary as a comment, and sets the options of each check and the settings of the
module's hooks at their defaults. A file's presence enables its module; edit it to turn checks and
hooks off, or delete it to disable the module.

Each path is reported on stdout as created or kept. Safe to re-run: existing files are never
overwritten, so new modules get their file and your edits stay.`,
	},
	{
		name: "install", newCmd: newInstallCmd,
		summary: "install the enabled modules' hooks into agent configs",
		long: `Reconcile hook configuration entries for Claude Code (.claude/settings.json), GitHub Copilot
(.github/hooks/wat.json), and Cursor (.cursor/hooks.json) with the hooks of the modules that the
repository's .wat/<module>.toml files enable.

Only native events that an enabled module handles are installed, one "wat hook --agent A --event E"
command per event however many hooks handle it. Stale wat-managed entries are removed or
replaced; other entries and fields are preserved. Re-run
after enabling or disabling a module or upgrading wat to a version that handles more events.

Each command names wat by absolute path, from --wat-path or resolved from PATH. A path with whitespace
or shell metacharacters is double-quoted and escaped.`,
	},
	{
		name: "hook", newCmd: newHookCmd,
		summary: "run the enabled modules' hooks for one agent event",
		long: `Run the hooks of the modules that the repository's .wat/<module>.toml files enable, for
one native event that an agent reports, reading the event payload from stdin.

Installed commands pass --agent and --event, and both are required. wat reads the payload once,
runs every hook that handles the event in module order, merges their responses, writes one
response to stdout and exits with the agent's code. An event that no hook of an enabled module handles writes
no response, warns on stderr and exits 0.

A hook, decode, merge or encode error exits 1, which Claude Code and Cursor treat as fail-open, and
so does a missing .wat/ directory or invalid configuration. With --fail-closed these failures exit
with the agent's deny code instead: 2 for Claude Code and Cursor. Copilot blocks on exit 1 and
treats exit 2 as a warning, so for Copilot the flag changes nothing. The codes of a successful run
are unchanged.`,
	},
	{
		name: "check", newCmd: newCheckCmd,
		summary: "run the checks enabled in .wat/",
		long: `Run the checks that the repository's .wat/<module>.toml files enable, the same way in CI and locally.

With no arguments every enabled check runs. "module" runs the enabled checks of one module and
"module/check" runs one check; naming a module or check that is unknown or not enabled is a usage
error and nothing runs. Checks run in module order, then check order, whatever the argument order.

Each finding is printed to stdout as "module/check: where: message". A check that could not do
its work prints "module/check: could not check: <error>" to stderr, and the remaining checks still
run. A check missing from a module's file is disabled; a file's presence enables its module. A
check's [checks.<name>] table also holds the options the check declares, and an unknown key or an
invalid value is a configuration error.

wat check needs only the .wat/ directory.

Exit codes: 0 no findings, 1 findings or invalid usage, 3 a check could not run, or no .wat/
directory or invalid configuration.`,
	},
	{
		name: "doctor", newCmd: newDoctorCmd,
		summary: "verify the .wat/ project and the installed hook entries",
		long: `Check that a .wat/ directory is found, that its module configuration is valid, and that the
installed hook entries match the events the enabled modules register (presence, stale entries,
duplicates, and command validity).

Missing install wiring, a disabled Claude Code hook setting and wat-on-PATH gaps are warnings (hooks
simply will not run). Exits 0 when all checks pass (warnings are allowed). Exits 4 when any check
fails, printing a suggested fix where one is known. Status labels are colored on a terminal;
NO_COLOR disables and FORCE_COLOR forces color.`,
	},
	{
		name: "version", newCmd: newVersionCmd,
		summary: "print the wat module / CLI version",
		long: `Print the module version of this wat build.

Tagged installs print the release tag (for example v0.4.0-alpha). Local builds with VCS
stamping print a pseudo-version. Builds without module or VCS version information fail.`,
	},
}

func run(args []string) int {
	// Kong requires a command, so the root flag is handled before it parses.
	if len(args) > 0 && args[0] == "--version" {
		return runVersion()
	}

	helped := false
	options := []kong.Option{
		kong.Name("wat"),
		kong.Description(rootDescription),
		kong.Writers(stdout, stderr),
		// Kong exits once it has printed help; when this returns it parses on.
		kong.Exit(func(int) { helped = true }),
	}
	commands := map[string]command{}
	long := map[string]string{}
	for _, c := range subcommands {
		commands[c.name], long[c.name] = c.newCmd(), c.long
		options = append(options, kong.DynamicCommand(c.name, c.summary, "", commands[c.name]))
	}
	parser := kong.Must(&struct{}{}, options...)
	for _, child := range parser.Model.Children {
		child.Detail = long[child.Name]
	}
	parsed, err := parser.Parse(args)
	if helped {
		return exitOK
	}
	if err != nil {
		return usageError(parser, err)
	}
	return commands[parsed.Selected().Name].run()
}

// usageError reports err on stderr, followed by the usage of the command it
// concerns when the arguments got that far, and returns exitUsage.
func usageError(parser *kong.Kong, err error) int {
	var parseErr *kong.ParseError
	if !errors.As(err, &parseErr) {
		_, _ = fmt.Fprintf(stderr, "wat: %v\n", err)
		return exitUsage
	}
	name := "wat"
	if command := parseErr.Context.Selected(); command != nil {
		name = fmt.Sprintf("wat %s", command.Name)
	}
	_, _ = fmt.Fprintf(stderr, "%s: %v\n\n", name, err)
	parser.Stdout = stderr
	if err := parseErr.Context.PrintUsage(false); err != nil {
		_, _ = fmt.Fprintf(stderr, "wat: print usage: %v\n", err)
	}
	return exitUsage
}
