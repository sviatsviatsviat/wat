package main

import (
	"io"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/doctor"
)

type doctorCmd struct {
	deps    doctor.Deps
	project loaded
	stdout  io.Writer
}

func (c doctorCmd) Run() error {
	// openProject leaves the root empty only when getwd failed, which is no
	// problem of the configuration.
	if c.project.root == "" {
		return c.project.err
	}
	ctx := doctor.Context{Root: c.project.root, ConfigErr: c.project.err, Hooks: c.project.hooks}
	return status(runDoctor(c.deps, ctx, c.stdout))
}

func runDoctor(deps doctor.Deps, ctx doctor.Context, stdout io.Writer) int {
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

const doctorHelp = `Check that the configuration in .wat.json, or the defaults without it, is valid, and that the
installed hook entries match the events the enabled modules register (presence, stale entries,
duplicates, and command validity).

Missing install wiring, a disabled Claude Code hook setting and wat-on-PATH gaps are warnings (hooks
simply will not run). Exits 0 when all checks pass (warnings are allowed). Exits 4 when any check
fails, printing a suggested fix where one is known, and 3 when the working directory cannot be read. Status labels are colored on a terminal;
NO_COLOR disables and FORCE_COLOR forces color.`

func (doctorCmd) Help() string { return doctorHelp }
