package doctor

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	claudeportable "github.com/sviatsviatsviat/wat/internal/hookapis/claude/portable"
	copilotportable "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/portable"
	cursorportable "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/portable"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/configtest"
)

const demoOn = `{"demo": {"enabled": true}}`

func offDemo() hooktest.Module {
	demo := hooktest.StopModule()
	demo.Off = true
	return demo
}

var testModules = hooktest.Build(
	hooktest.Agents(claudeportable.Register, copilotportable.Register, cursorportable.Register),
	offDemo(),
	hooktest.Module{Name: "bare"},
)

func runDeps(t *testing.T, dir string) (Deps, Context) {
	t.Helper()
	deps := DefaultDeps()
	deps.Getenv = func(string) string { return "" }
	deps.LookPath = func(string) (string, error) { return filepath.Join(dir, "bin", "wat"), nil }
	return deps, Context{Root: dir, Hooks: hooktest.Load(t, dir, testModules).Hooks()}
}

func TestRun_withoutConfigFile(t *testing.T) {
	dir := t.TempDir()
	results := Run(runDeps(t, dir))

	if got := FailCount(results); got != 0 {
		t.Fatalf("fail count = %d, want none\n%#v", got, results)
	}
	if !hasMessageContaining(results, fmt.Sprintf("no .wat.json in %s; the defaults apply", dir)) {
		t.Fatalf("results = %#v", results)
	}
}

func TestRun_invalidConfig(t *testing.T) {
	deps, ctx := runDeps(t, t.TempDir())
	ctx.Hooks, ctx.ConfigErr = nil, errors.New(`.wat.json: no module named "nosuch"`)
	results := Run(deps, ctx)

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
	results := Run(runDeps(t, hooktest.Project(t, "")))

	if FailCount(results) != 0 || statusCount(results, warn) != 0 {
		t.Fatalf("an empty project must pass cleanly: %#v", results)
	}
	if !hasMessageContaining(results, ".wat.json configuration is valid") || !hasMessageContaining(results, "no enabled hook") {
		t.Fatalf("results = %#v", results)
	}
}

func TestRun_enabledModuleNeedsInstall(t *testing.T) {
	dir := hooktest.Project(t, demoOn)
	results := Run(runDeps(t, dir))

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
		hooksKey: []any{map[string]any{typeKey: commandType, commandType: configtest.HookCommand(filepath.Join(dir, "bin", "wat"), "claude", "SessionEnd")}},
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(claudeDir, "settings.json"), body, 0o600); err != nil {
		t.Fatal(err)
	}

	results := Run(runDeps(t, dir))
	if !hasMessageContaining(results, `unregistered --event "SessionEnd" is still installed`) {
		t.Fatalf("stale entry not reported: %#v", results)
	}
	if FailCount(results) != 1 {
		t.Fatalf("fail count = %d, want 1\n%#v", FailCount(results), results)
	}
}
