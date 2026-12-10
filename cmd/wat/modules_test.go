package main

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestCompiledModules_valid(t *testing.T) {
	if err := hooktest.Validate(compiledModules); err != nil {
		t.Fatalf("compiledModules() is not a valid module list: %v", err)
	}
}

func TestCompiledModules_aDisabledModuleRegistersNothing(t *testing.T) {
	var asked []string
	r := compiledModules(disabledStore{asked: &asked})
	if len(asked) == 0 {
		t.Fatal("no module asked for its settings")
	}
	if len(r.Checks()) != 0 || len(r.Hooks()) != 0 {
		t.Fatalf("modules %v registered %d checks and %d hooks, want none", asked, len(r.Checks()), len(r.Hooks()))
	}
}
