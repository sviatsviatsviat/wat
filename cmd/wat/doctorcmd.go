package main

import "github.com/sviatsviatsviat/wat/cmd/wat/internal/doctor"

type doctorCmd struct {
	deps    doctor.Deps
	project loaded
}

func (c doctorCmd) Run() error {
	ctx := doctor.Context{Root: c.project.root, ConfigErr: c.project.err, Hooks: c.project.hooks}
	// openProject leaves the root empty only when it found no project.
	if c.project.root == "" {
		ctx = doctor.Context{ProjectErr: c.project.err}
	}
	return status(runDoctor(c.deps, ctx))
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

const doctorHelp = `Check that the current directory holds a .wat.json, that its configuration is valid, and that the
installed hook entries match the events the enabled modules register (presence, stale entries,
duplicates, and command validity).

Missing install wiring, a disabled Claude Code hook setting and wat-on-PATH gaps are warnings (hooks
simply will not run). Exits 0 when all checks pass (warnings are allowed). Exits 4 when any check
fails, printing a suggested fix where one is known. Status labels are colored on a terminal;
NO_COLOR disables and FORCE_COLOR forces color.`

func (doctorCmd) Help() string { return doctorHelp }
