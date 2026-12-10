package main

import (
	"os"
	"slices"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

func TestCompiledModules_valid(t *testing.T) {
	if err := hooktest.Validate(func(store setting.Store) *modules.Registry { return compiledModules(store, nil) }); err != nil {
		t.Fatalf("compiledModules() is not a valid module list: %v", err)
	}
}

func TestCompiledModules_aDisabledModuleRegistersNothing(t *testing.T) {
	var asked []string
	r := compiledModules(disabledStore{asked: &asked}, nil)
	if len(asked) == 0 {
		t.Fatal("no module asked for its settings")
	}
	if len(r.Checks()) != 0 || len(r.Hooks()) != 0 {
		t.Fatalf("modules %v registered %d checks and %d hooks, want none", asked, len(r.Checks()), len(r.Hooks()))
	}
}

func TestNewCLIReadsSettingsOnce(t *testing.T) {
	root := hooktest.Project(t, map[string]string{"files.toml": "[checks.size]\nenabled = true", "dependencies.toml": ""})
	locate := project.DefaultDeps()
	locate.Getenv = func(string) string { return root }
	dirs, reads := 0, 0
	disk := config.Deps{
		ReadDir:  func(path string) ([]os.DirEntry, error) { dirs++; return os.ReadDir(path) },
		ReadFile: func(path string) ([]byte, error) { reads++; return os.ReadFile(path) },
	}
	c := newCLI(locate, disk)
	if dirs != 1 || reads != 2 {
		t.Fatalf("directory reads = %d, file reads = %d", dirs, reads)
	}
	if err := c.Check.deps.ProjectErr; err != nil {
		t.Fatal(err)
	}
	if checks := c.Check.deps.Checks; len(checks) != 1 || checks[0].Name != "files/size" {
		t.Fatalf("checks = %v", checks)
	}
	if len(c.Hook.deps.Hooks) != 1 || len(c.Install.config.Hooks) != 1 || len(c.Doctor.project.Hooks) != 1 {
		t.Fatal("expected the dependencies hook in hook, install and doctor")
	}
	var names []string
	for _, file := range c.Init.files {
		names = append(names, file.Name)
	}
	want := []string{"agent-context", "docs", "files", "decisions", "changelog", "ci-pins", "exemptions", "dependencies"}
	if !slices.Equal(names, want) {
		t.Fatalf("init template order = %v, want %v", names, want)
	}
}
