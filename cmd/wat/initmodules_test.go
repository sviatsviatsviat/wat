package main

import (
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/settings/settingstest"
)

var compiledModuleNames = []string{"agentContext", "docs", "files", "decisions", "changelog", "ciPins", "exemptions", "dependencies"}

func TestInitModules_valid(t *testing.T) {
	if err := hooktest.Validate(initAgents(), registerModules); err != nil {
		t.Fatalf("registerModules() is not a valid module list: %v", err)
	}
}

func TestInitModules_aDisabledModuleRegistersNothing(t *testing.T) {
	cfg := &settingstest.Config{Modules: map[string]string{}}
	for _, name := range compiledModuleNames {
		cfg.Modules[name] = `{"enabled": false}`
	}
	r := initModules(cfg)
	if !slices.Equal(cfg.Asked, compiledModuleNames) {
		t.Fatalf("modules asked for their settings = %v, want every module, in order: %v", cfg.Asked, compiledModuleNames)
	}
	if len(r.Checks()) != 0 {
		t.Fatalf("checks of disabled modules = %+v, want none", r.Checks())
	}
	if len(r.Hooks()) != 0 {
		t.Fatalf("modules %v registered %d hooks while disabled, want none", cfg.Asked, len(r.Hooks()))
	}
}
