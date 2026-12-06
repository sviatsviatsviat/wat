package main

import (
	"flag"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/doctor"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
)

func newDoctorCmd() *subcommandRunner {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	return &subcommandRunner{
		name:    "doctor",
		summary: "verify toolchain, script, cache, and install state",
		long: "Check the Go toolchain and its compatibility with .wat/go.mod, the project files and that they\n" +
			"compile, the build cache, the registered native events, and the installed hook entries (presence,\n" +
			"disabled hooks, stale entries, duplicates, and command validity).\n\n" +
			"Missing install wiring and wat-on-PATH gaps are warnings (hooks simply will not run).\n" +
			"Exits 0 when all checks pass (warnings are allowed). Exits 4 when any check fails, printing a\n" +
			"suggested fix where one is known. Status labels are colored on a terminal; NO_COLOR disables\n" +
			"and FORCE_COLOR forces color.",
		fs: fs,
		run: func() int {
			return runDoctor(defaultDoctorDeps())
		},
	}
}

type doctorDeps struct {
	doctor.Deps
}

func defaultDoctorDeps() doctorDeps {
	d := doctor.DefaultDeps()
	d.WatVersion = watModuleVersionFn()
	return doctorDeps{Deps: d}
}

func runDoctor(deps doctorDeps) int {
	proj := project.Deps{
		Getenv: deps.Getenv,
		Getwd:  deps.Getwd,
		Stat:   deps.Stat,
	}
	watDir, watErr := project.Resolve(proj)
	ctx := doctor.Context{WatDir: watDir, WatErr: watErr}
	results := doctor.Run(deps.Deps, ctx)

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
