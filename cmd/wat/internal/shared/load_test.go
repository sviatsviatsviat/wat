package shared

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/modules"
)

var projectTestModules = hooktest.Build(hooktest.Agents(), hooktest.Module{Name: "demo", Checks: []hooktest.Check{
	{Name: "clean", Run: func(context.Context, *checksapi.Repo) error { return nil }},
}})

func load(root string) (string, *modules.Registry, func() ([]byte, error), error) {
	return Load(func() (string, error) { return root, nil }, projectTestModules)
}

func TestLoad_noWorkingDirectory(t *testing.T) {
	boom := errors.New("boom")

	root, registry, encode, err := Load(func() (string, error) { return "", boom }, projectTestModules)

	if !errors.Is(err, boom) || root != "" || registry != nil || encode != nil {
		t.Fatalf("Load = root %q, %v, want only the getwd error", root, err)
	}
}

func TestLoad_aMissingFileReadsAsDefaults(t *testing.T) {
	dir := t.TempDir()

	root, registry, encode, err := load(dir)

	if err != nil || root != dir || len(registry.Checks()) == 0 || encode == nil {
		t.Fatalf("Load of a directory without .wat.json = root %q, %v, want the defaults", root, err)
	}
}

func TestLoad_loadsNothing(t *testing.T) {
	unreadable := t.TempDir()
	if err := os.Mkdir(filepath.Join(unreadable, WatFile), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, dir := range map[string]string{
		"an invalid configuration":      hooktest.Project(t, `{"nope": {}}`),
		"a directory named like a file": unreadable,
	} {
		t.Run(name, func(t *testing.T) {
			root, registry, encode, err := load(dir)

			if err == nil || root != dir || registry != nil || encode != nil {
				t.Fatalf("Load = root %q, %v, want only the root and the error", root, err)
			}
		})
	}
}
