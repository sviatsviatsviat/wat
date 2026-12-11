package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
	"github.com/sviatsviatsviat/wat/internal/settings/settingstest"
)

// compiledModuleNames is the modules compiled into wat, in the order wat runs them.
var compiledModuleNames = []string{"agent-context", "docs", "files", "decisions", "changelog", "ci-pins", "exemptions", "dependencies"}

func TestCompiledModules_valid(t *testing.T) {
	if err := hooktest.Validate(compiledModules); err != nil {
		t.Fatalf("compiledModules() is not a valid module list: %v", err)
	}
}

func TestCompiledModules_aDisabledModuleRegistersChecksThatDoNothingAndNoHooks(t *testing.T) {
	cfg := &settingstest.Config{Modules: map[string]string{}}
	for _, name := range compiledModuleNames {
		cfg.Modules[name] = `{"enabled": false}`
	}
	r := compiledModules(cfg)
	if !slices.Equal(cfg.Asked, compiledModuleNames) {
		t.Fatalf("modules asked for their settings = %v, want every module, in order: %v", cfg.Asked, compiledModuleNames)
	}
	if len(r.Checks()) == 0 {
		t.Fatal("a disabled module must still register its checks")
	}
	for _, c := range r.Checks() {
		if c.Enabled() {
			t.Errorf("check %s of a disabled module is enabled", c.Name)
		}
	}
	if len(r.Hooks()) != 0 {
		t.Fatalf("modules %v registered %d hooks while disabled, want none", cfg.Asked, len(r.Hooks()))
	}
}

func TestLoadProject_emptyConfigurationReportsNoProblemAndEnablesEveryModule(t *testing.T) {
	for _, config := range []string{"{}", ""} {
		root := hooktest.Project(t, config)
		got, err := loader{build: compiledModules}.loadProject(root)
		if err != nil {
			t.Fatalf("loadProject(%q) = %v, want every default to pass its own validation", config, err)
		}
		var checks []string
		for _, c := range got.checks {
			if c.Enabled() {
				checks = append(checks, c.Name)
			}
		}
		want := []string{
			"agent-context/agents-import", "agent-context/skills", "docs/links", "files/size", "decisions/records",
			"changelog/format", "ci-pins/actions",
		}
		if !slices.Equal(checks, want) {
			t.Errorf("enabled checks = %v, want every module on by default: %v", checks, want)
		}
		if len(got.hooks) != 3+3+1 {
			t.Errorf("%d hooks, want the decisions (3), exemptions (3) and dependencies (1) hooks", len(got.hooks))
		}
	}
}

// configDeps reads .wat.json from the file system.

func TestLoadProject_aMissingFileReadsAsDefaults(t *testing.T) {
	got, err := loader{build: compiledModules}.loadProject(t.TempDir())
	if err != nil || len(got.checks) == 0 || got.config == nil {
		t.Fatalf("loadProject of a directory without .wat.json = %+v, %v, want the defaults", got, err)
	}
}

func TestLoadProject_errors(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   string
	}{
		{name: "rejected setting", config: `{"files": {"size": {"max-kib": 0}}}`, want: ".wat.json: files.size.max-kib: must be at least 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := loader{build: compiledModules}.loadProject(hooktest.Project(t, tt.config))
			if err == nil || err.Error() != tt.want {
				t.Fatalf("loadProject error = %v, want %q", err, tt.want)
			}
			if len(got.checks) != 0 || len(got.hooks) != 0 || got.config != nil {
				t.Fatalf("loadProject of an invalid configuration returned %+v, want only the root", got)
			}
		})
	}
}

func TestNewCLI_everyCommandLoadsTheProjectOnceAndVersionNone(t *testing.T) {
	root := hooktest.Project(t, `{"files": {"size": {"max-kib": 1}}, "dependencies": {"hooks": {"commands": ["^x"]}}}`)
	locate := project.DefaultDeps()
	locate.Getenv = func(string) string { return root }
	// Each load reads .wat.json and then registers the modules once.
	loads := 0
	load := loader{location: locate, build: func(cfg settings.Config) *modules.Registry { loads++; return compiledModules(cfg) }}
	if newCLI(load); loads != 0 {
		t.Fatalf("newCLI loaded the project %d times, want it left to the commands", loads)
	}

	outBuf, _ := captureStreams(t)
	// Rebuild the commands now that the streams are captured.
	commands := newCLI(load)
	tests := []struct {
		args      []string
		wantLoads int
	}{
		{args: []string{"version"}, wantLoads: 0},
		{args: []string{"check", "files"}, wantLoads: 1},
		{args: []string{"doctor"}, wantLoads: 1},
		{args: []string{"hook", "--agent", "claude", "--event", "NoSuchEvent"}, wantLoads: 1},
	}
	for _, tt := range tests {
		loads = 0
		outBuf.Reset()
		run(tt.args, commands)
		if loads != tt.wantLoads {
			t.Errorf("wat %s loaded the project %d times, want %d", strings.Join(tt.args, " "), loads, tt.wantLoads)
		}
	}
}
