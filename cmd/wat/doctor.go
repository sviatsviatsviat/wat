package main

import (
	"flag"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/doctor"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/modules"
)

func newDoctorCmd() *subcommandRunner {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	return &subcommandRunner{
		name:    "doctor",
		summary: "verify the .wat/ project and the installed hook entries",
		long: "Check that a .wat/ directory is found, that its module configuration is valid, and that the\n" +
			"installed hook entries match the events the enabled modules register (presence, stale entries,\n" +
			"duplicates, entries written by an older wat run command, and command validity).\n\n" +
			"Missing install wiring, a disabled Claude Code hook setting and wat-on-PATH gaps are warnings (hooks\n" +
			"simply will not run). Exits 0 when all checks pass (warnings are allowed). Exits 4 when any check\n" +
			"fails, printing a suggested fix where one is known. Status labels are colored on a terminal;\n" +
			"NO_COLOR disables and FORCE_COLOR forces color.",
		fs: fs,
		run: func() int {
			return runDoctor(defaultDoctorDeps())
		},
	}
}

type doctorDeps struct {
	doctor.Deps
	// Modules is every module wat knows.
	Modules []module.Module
}

func defaultDoctorDeps() doctorDeps {
	return doctorDeps{Deps: doctor.DefaultDeps(), Modules: modules.All()}
}

func runDoctor(deps doctorDeps) int {
	results := doctor.Run(deps.Deps, deps.Modules)

	failCount := doctor.FailCount(results)
	color := doctor.ColorEnabled(deps.Deps, stdout)
	for _, r := range results {
		doctor.PrintResult(stdout, r, color)
	}
	if failCount > 0 {
		doctor.PrintFailureSummary(stdout, failCount, color)
		return exitCheckFailed
	}
	return exitOK
}
