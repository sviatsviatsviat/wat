package main

import (
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/doctor"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

type doctorDeps struct {
	doctor.Deps
	// Modules builds every module wat knows with the settings of the
	// setting.Store it is given.
	Modules func(setting.Store) *modules.Registry
}
