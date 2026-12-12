package shared

import (
	"context"
	"errors"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

var projectTestModules = hooktest.Build(hooktest.Agents(), hooktest.Module{Name: "demo", Checks: []hooktest.Check{
	{Name: "clean", Run: func(context.Context, *checksapi.Repo) error { return nil }},
}})

func TestOpenProject(t *testing.T) {
	root := hooktest.Project(t, "{}")
	got := OpenProject(func() (string, error) { return root, nil }, projectTestModules)
	if got.Err != nil || got.Root != root {
		t.Fatalf("OpenProject = root %q, %v, want %q", got.Root, got.Err, root)
	}

	boom := errors.New("boom")
	got = OpenProject(func() (string, error) { return "", boom }, projectTestModules)
	if !errors.Is(got.Err, boom) || got.Root != "" {
		t.Fatalf("OpenProject = root %q, %v, want the getwd error", got.Root, got.Err)
	}
}

func TestLoadProject_aMissingFileReadsAsDefaults(t *testing.T) {
	got := loadProject(t.TempDir(), projectTestModules)
	if got.Err != nil || len(got.Checks) == 0 || got.config == nil {
		t.Fatalf("loadProject of a directory without .wat.json = %+v, want the defaults", got)
	}
}

func TestLoadProject_anInvalidConfigurationLoadsNothing(t *testing.T) {
	root := hooktest.Project(t, `{"nope": {}}`)
	got := loadProject(root, projectTestModules)
	if got.Err == nil || got.Root != root || len(got.Checks) != 0 || got.config != nil {
		t.Fatalf("loadProject of an invalid configuration returned %+v, want only the root and the error", got)
	}
}
