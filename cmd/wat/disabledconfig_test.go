package main

import (
	"github.com/sviatsviatsviat/wat/internal/setting"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

// disabledConfig is a setting.Config that disables every module and records the
// name of each that asks.
type disabledConfig struct{ asked *[]string }

func (c disabledConfig) Module(name string, _ bool) setting.Source {
	*c.asked = append(*c.asked, name)
	return &settingtest.Source{Module: name, Disabled: true}
}
