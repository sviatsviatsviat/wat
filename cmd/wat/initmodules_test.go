package main

import (
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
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

func TestInitModules_emptyConfigurationEnablesEveryModule(t *testing.T) {
	for _, config := range []string{"{}", ""} {
		root := hooktest.Project(t, config)
		_, registry, _, err := shared.Load(func() (string, error) { return root, nil }, initModules)
		if err != nil {
			t.Fatalf("Load(%q) = %v, want every default to pass its own validation", config, err)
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
}

func TestInitModules_aRejectedSettingIsReported(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   string
	}{
		{name: "rejected setting", config: `{"files": {"size": {"maxKib": 0}}}`, want: ".wat.json: files.size.maxKib: must be at least 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := hooktest.Project(t, tt.config)
			_, _, _, err := shared.Load(func() (string, error) { return root, nil }, initModules)
			if err == nil || err.Error() != tt.want {
				t.Fatalf("Load error = %v, want %q", err, tt.want)
			}
		})
	}
}
