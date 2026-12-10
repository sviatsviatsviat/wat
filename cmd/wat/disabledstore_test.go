package main

import (
	"github.com/sviatsviatsviat/wat/internal/setting"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

// disabledStore is a setting.Store that disables every module and records the
// name of each that asks.
type disabledStore struct{ asked *[]string }

func (s disabledStore) Module(name string) setting.Source {
	*s.asked = append(*s.asked, name)
	return &settingtest.Source{Module: name, Disabled: true}
}
