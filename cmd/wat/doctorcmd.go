package main

import "github.com/sviatsviatsviat/wat/cmd/wat/internal/doctor"

type doctorCmd struct{}

func newDoctorCmd() command { return &doctorCmd{} }

func (doctorCmd) run() int {
	return runDoctor(defaultDoctorDeps())
}

func defaultDoctorDeps() doctorDeps {
	return doctorDeps{Deps: doctor.DefaultDeps(), Modules: compiledModules()}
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
