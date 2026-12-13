package main

import (
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/settings/settingstest"
)

var compiledModuleNames = []string{"agentContext", "docs", "files", "decisions", "changelog", "ciPins", "exemptions", "dependencies"}

func TestInitModules_valid(t *testing.T) {
	if err := hooktest.Validate(initAgents(), initModules); err != nil {
		t.Fatalf("initModules() is not a valid module list: %v", err)
	}
}

func TestInitModules_aDisabledModuleRegistersNothing(t *testing.T) {
	cfg := &settingstest.Config{Modules: map[string]string{}}
	for _, name := range compiledModuleNames {
		cfg.Modules[name] = `{"enabled": false}`
	}
	r := initModules(cfg)
	if len(cfg.Errs) != 0 {
		t.Fatalf("disabled settings errors = %v", cfg.Errs)
	}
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

func TestInitModules_defaultsEnableEveryModule(t *testing.T) {
	var cfg settingstest.Config
	registry := initModules(&cfg)
	if len(cfg.Errs) != 0 {
		t.Fatalf("default settings errors = %v", cfg.Errs)
	}
	var checks []string
	for _, c := range registry.Checks() {
		checks = append(checks, c.Name)
	}
	want := []string{
		"agentContext.agentsImport", "agentContext.skills", "docs.links", "files.size", "decisions.records",
		"changelog.format", "ciPins.actions",
	}
	if !slices.Equal(checks, want) {
		t.Errorf("enabled checks = %v, want every module on by default: %v", checks, want)
	}
	if hooks := registry.Hooks(); len(hooks) != 3+3+1 {
		t.Errorf("%d hooks, want the decisions (3), exemptions (3) and dependencies (1) hooks", len(hooks))
	}
}

func TestInitModules_recordsRejectedSetting(t *testing.T) {
	cfg := &settingstest.Config{Modules: map[string]string{
		"files": `{"size": {"maxKib": 0}}`,
	}}
	initModules(cfg)
	const want = "files.size.maxKib: must be at least 1"
	if len(cfg.Errs) != 1 || cfg.Errs[0].Error() != want {
		t.Fatalf("settings errors = %v, want %q", cfg.Errs, want)
	}
}
