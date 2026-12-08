package main

import (
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/doctor"
	"github.com/sviatsviatsviat/wat/internal/modules"
)

type doctorDeps struct {
	doctor.Deps
	// Modules is every module wat knows.
	Modules []modules.Module
}
