package doctor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	claudeportable "github.com/sviatsviatsviat/wat/internal/hookapis/claude/portable"
	copilotportable "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/portable"
	cursorportable "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/portable"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
)

// demoOn is the config file of module demo that enables its one hook.
const demoOn = ""

func testModules() []modules.Module {
	return []modules.Module{
		hooktest.StopModule(claudeportable.Manifest(), copilotportable.Manifest(), cursorportable.Manifest()),
		{Name: "bare"},
	}
}

// runDeps returns deps whose working directory is dir and whose environment is
// empty, so only the injected state is observed.
func runDeps(dir string) Deps {
	deps := DefaultDeps()
	deps.Getenv = func(string) string { return "" }
	deps.Getwd = func() (string, error) { return dir, nil }
	deps.LookPath = func(string) (string, error) { return filepath.Join(dir, "bin", "wat"), nil }
	return deps
}

func TestRun_withoutProject(t *testing.T) {
	results := Run(runDeps(t.TempDir()), hooktest.Modules(testModules()...))

	if got := FailCount(results); got != 1 {
		t.Fatalf("fail count = %d, want only the project failure\n%#v", got, results)
	}
	if !hasMessageContaining(results, "no .wat/ directory found") {
		t.Fatalf("results = %#v", results)
	}
}

func TestRun_invalidConfig(t *testing.T) {
	dir := hooktest.Project(t, map[string]string{"nosuch.toml": ""})
	results := Run(runDeps(dir), hooktest.Modules(testModules()...))

	if !hasMessageContaining(results, `no module named "nosuch"`) {
		t.Fatalf("config error missing: %#v", results)
	}
	if !hasMessageContaining(results, "cannot verify install without a valid module configuration") {
		t.Fatalf("install check must report it cannot run: %#v", results)
	}
	if FailCount(results) != 2 {
		t.Fatalf("fail count = %d, want 2\n%#v", FailCount(results), results)
	}
}

func TestRun_emptyProject(t *testing.T) {
	results := Run(runDeps(hooktest.Project(t, nil)), hooktest.Modules(testModules()...))

	if FailCount(results) != 0 || statusCount(results, Warn) != 0 {
		t.Fatalf("an empty project must pass cleanly: %#v", results)
	}
	if !hasMessageContaining(results, "0 module(s) enabled") || !hasMessageContaining(results, "no enabled hook") {
		t.Fatalf("results = %#v", results)
	}
}

func TestRun_enabledModuleNeedsInstall(t *testing.T) {
	dir := hooktest.Project(t, map[string]string{"demo.toml": demoOn})
	results := Run(runDeps(dir), hooktest.Modules(testModules()...))

	if FailCount(results) != 0 {
		t.Fatalf("missing install entries must only warn: %#v", results)
	}
	if !hasMessageContaining(results, "1 module(s) enabled") {
		t.Fatalf("results = %#v", results)
	}
	for _, agent := range []string{"claude", "copilot", "cursor"} {
		if !hasMessageContaining(results, agent+": hook config file missing") {
			t.Fatalf("no warning for %s: %#v", agent, results)
		}
	}
}

func TestRun_disabledModuleExpectsNoEntries(t *testing.T) {
	// demo has a hook but the repository has no demo.toml, so a leftover
	// wat entry is stale.
	dir := hooktest.Project(t, map[string]string{"bare.toml": ""})
	claudeDir := filepath.Join(dir, ".claude")
	if err := os.MkdirAll(claudeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{hooksKey: map[string]any{"SessionEnd": []any{map[string]any{
		hooksKey: []any{map[string]any{typeKey: commandType, commandType: installcfg.WatHookCommand(filepath.Join(dir, "bin", "wat"), "claude", "SessionEnd")}},
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(claudeDir, "settings.json"), body, 0o600); err != nil {
		t.Fatal(err)
	}

	results := Run(runDeps(dir), hooktest.Modules(testModules()...))
	if !hasMessageContaining(results, `unregistered --event "SessionEnd" is still installed`) {
		t.Fatalf("stale entry not reported: %#v", results)
	}
	if FailCount(results) != 1 {
		t.Fatalf("fail count = %d, want 1\n%#v", FailCount(results), results)
	}
}
