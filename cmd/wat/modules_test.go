package main

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

// compiledModuleNames is the modules compiled into wat, in the order wat runs them.
var compiledModuleNames = []string{"agent-context", "docs", "files", "decisions", "changelog", "ci-pins", "exemptions", "dependencies"}

func TestCompiledModules_valid(t *testing.T) {
	if err := hooktest.Validate(compiledModules); err != nil {
		t.Fatalf("compiledModules() is not a valid module list: %v", err)
	}
}

func TestCompiledModules_aDisabledModuleRegistersChecksThatDoNothingAndNoHooks(t *testing.T) {
	var asked []string
	r := compiledModules(disabledConfig{asked: &asked})
	if !slices.Equal(asked, compiledModuleNames) {
		t.Fatalf("modules asked for their settings = %v, want every module, in order: %v", asked, compiledModuleNames)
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
		t.Fatalf("modules %v registered %d hooks while disabled, want none", asked, len(r.Hooks()))
	}
}

func TestLoadProject_emptyConfigurationReportsNoProblemAndEnablesEveryModule(t *testing.T) {
	for _, config := range []string{"{}", ""} {
		root := hooktest.Project(t, config)
		got, err := loader{disk: configDeps(), build: compiledModules}.loadProject(root)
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
func configDeps() config.Deps { return config.DefaultDeps() }

func TestLoadProject_aMissingFileReadsAsDefaults(t *testing.T) {
	got, err := loader{disk: configDeps(), build: compiledModules}.loadProject(t.TempDir())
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
		{name: "invalid JSON", config: "{", want: ".wat.json: jsontext: unexpected EOF after offset 1"},
		{name: "unknown module", config: `{"nope": {}}`, want: `.wat.json: no module named "nope"`},
		{name: "unknown check", config: `{"files": {"nope": {}}}`, want: `.wat.json: module "files" has no check "nope" (checks: size)`},
		{name: "unknown setting", config: `{"files": {"size": {"max": 1}}}`, want: ".wat.json: unknown key files.size.max"},
		{name: "rejected setting", config: `{"files": {"size": {"max-kib": 0}}}`, want: ".wat.json: files.size.max-kib: must be at least 1"},
		{name: "unknown hook setting", config: `{"decisions": {"hooks": {"bas": "x"}}}`, want: ".wat.json: unknown key decisions.hooks.bas"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := loader{disk: configDeps(), build: compiledModules}.loadProject(hooktest.Project(t, tt.config))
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
	reads := 0
	disk := config.Deps{ReadFile: func(path string) ([]byte, error) { reads++; return os.ReadFile(path) }}
	if newCLI(locate, disk); reads != 0 {
		t.Fatalf("newCLI read the configuration %d times, want it left to the commands", reads)
	}

	outBuf, _ := captureStreams(t)
	// Rebuild the commands now that the streams are captured.
	commands := newCLI(locate, disk)
	tests := []struct {
		args      []string
		wantReads int
	}{
		{args: []string{"version"}, wantReads: 0},
		{args: []string{"check", "files"}, wantReads: 1},
		{args: []string{"doctor"}, wantReads: 1},
		{args: []string{"hook", "--agent", "claude", "--event", "NoSuchEvent"}, wantReads: 1},
	}
	for _, tt := range tests {
		reads = 0
		outBuf.Reset()
		run(tt.args, commands)
		if reads != tt.wantReads {
			t.Errorf("wat %s read .wat.json %d times, want %d", strings.Join(tt.args, " "), reads, tt.wantReads)
		}
	}
}
