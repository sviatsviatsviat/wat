package doctor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	claudeportable "github.com/sviatsviatsviat/wat/internal/hookapis/claude/portable"
	copilotportable "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/portable"
	cursorportable "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/portable"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/configtest"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
)

// demoOn is the configuration that enables module demo and its one hook.
const demoOn = `{"demo": {"enabled": true}}`

// offDemo is the demo module, whose Stop hook every agent adopts, off by default.
func offDemo() hooktest.Module {
	demo := hooktest.StopModule()
	demo.Off = true
	return demo
}

// testModules registers the demo module and the bare module.
var testModules = hooktest.Build(
	hooktest.Agents(claudeportable.Manifest(), copilotportable.Manifest(), cursorportable.Manifest()),
	offDemo(),
	hooktest.Module{Name: "bare"},
)

// runDeps returns deps whose working directory is dir and whose environment is
// empty, so only the injected state is observed.
func runDeps(dir string) (Deps, Context) {
	deps := DefaultDeps()
	deps.Getenv = func(string) string { return "" }
	deps.LookPath = func(string) (string, error) { return filepath.Join(dir, "bin", "wat"), nil }
	root, err := configtest.Root(dir)
	ctx := Context{ProjectErr: err}
	if err == nil {
		ctx.Root = root
		r, err := configtest.Load(root, testModules)
		ctx.ConfigErr = err
		if err == nil {
			ctx.Hooks = r.Hooks()
		}
	}
	return deps, ctx
}

func TestRun_withoutProject(t *testing.T) {
	results := Run(runDeps(t.TempDir()))

	if got := FailCount(results); got != 1 {
		t.Fatalf("fail count = %d, want only the project failure\n%#v", got, results)
	}
	if !hasMessageContaining(results, "no .wat.json found") {
		t.Fatalf("results = %#v", results)
	}
}

func TestRun_invalidConfig(t *testing.T) {
	dir := hooktest.Project(t, `{"nosuch": {}}`)
	results := Run(runDeps(dir))

	if !hasMessageContaining(results, `no module named "nosuch"`) {
		t.Fatalf("config error missing: %#v", results)
	}
	if !hasMessageContaining(results, "cannot verify install without a valid .wat.json") {
		t.Fatalf("install check must report it cannot run: %#v", results)
	}
	if FailCount(results) != 2 {
		t.Fatalf("fail count = %d, want 2\n%#v", FailCount(results), results)
	}
}

func TestRun_emptyProject(t *testing.T) {
	results := Run(runDeps(hooktest.Project(t, "")))

	if FailCount(results) != 0 || statusCount(results, Warn) != 0 {
		t.Fatalf("an empty project must pass cleanly: %#v", results)
	}
	if !hasMessageContaining(results, ".wat.json configuration is valid") || !hasMessageContaining(results, "no enabled hook") {
		t.Fatalf("results = %#v", results)
	}
}

func TestRun_enabledModuleNeedsInstall(t *testing.T) {
	dir := hooktest.Project(t, demoOn)
	results := Run(runDeps(dir))

	if FailCount(results) != 0 {
		t.Fatalf("missing install entries must only warn: %#v", results)
	}
	if !hasMessageContaining(results, ".wat.json configuration is valid") {
		t.Fatalf("results = %#v", results)
	}
	for _, agent := range []string{"claude", "copilot", "cursor"} {
		if !hasMessageContaining(results, agent+": hook config file missing") {
			t.Fatalf("no warning for %s: %#v", agent, results)
		}
	}
}

func TestRun_disabledModuleExpectsNoEntries(t *testing.T) {
	// demo has a hook but the repository leaves the module off, so a leftover
	// wat entry is stale.
	dir := hooktest.Project(t, `{"bare": {}}`)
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

	results := Run(runDeps(dir))
	if !hasMessageContaining(results, `unregistered --event "SessionEnd" is still installed`) {
		t.Fatalf("stale entry not reported: %#v", results)
	}
	if FailCount(results) != 1 {
		t.Fatalf("fail count = %d, want 1\n%#v", FailCount(results), results)
	}
}
