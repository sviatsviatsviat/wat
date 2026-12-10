package main

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

func TestCompiledModules_valid(t *testing.T) {
	if err := hooktest.Validate(compiledModules(settingtest.Store{})); err != nil {
		t.Fatalf("compiledModules() is not a valid module list: %v", err)
	}
}
