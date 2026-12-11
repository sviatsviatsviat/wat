package main

import "github.com/sviatsviatsviat/wat/cmd/wat/internal/doctor"

type doctorCmd struct {
	loader loader
	deps   doctor.Deps
}

func (c doctorCmd) Run() error {
	return status(runDoctor(c.deps, c.context()))
}

// context loads the project for the doctor checks, which tell a missing
// project from an invalid configuration.
func (c doctorCmd) context() doctor.Context {
	root, err := c.loader.resolve()
	if err != nil {
		return doctor.Context{ProjectErr: err}
	}
	project, err := c.loader.loadProject(root)
	return doctor.Context{Root: root, ConfigErr: err, Hooks: project.hooks}
}

func runDoctor(deps doctor.Deps, ctx doctor.Context) int {
	results := doctor.Run(deps, ctx)

	failCount := doctor.FailCount(results)
	color := doctor.ColorEnabled(deps, stdout)
	for _, r := range results {
		doctor.PrintResult(stdout, r, color)
	}
	if failCount > 0 {
		doctor.PrintFailureSummary(stdout, failCount, color)
		return exitCheckFailed
	}
	return exitOK
}

// doctorHelp is what "wat doctor --help" prints below the summary.
const doctorHelp = `Check that a .wat.json is found, that its configuration is valid, and that the
installed hook entries match the events the enabled modules register (presence, stale entries,
duplicates, and command validity).

Missing install wiring, a disabled Claude Code hook setting and wat-on-PATH gaps are warnings (hooks
simply will not run). Exits 0 when all checks pass (warnings are allowed). Exits 4 when any check
fails, printing a suggested fix where one is known. Status labels are colored on a terminal;
NO_COLOR disables and FORCE_COLOR forces color.`

func (doctorCmd) Help() string { return doctorHelp }
