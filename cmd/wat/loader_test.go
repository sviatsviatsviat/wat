package main

import (
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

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
