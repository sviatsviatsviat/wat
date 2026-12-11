package config

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

const claudePreToolUse = "PreToolUse"

func run(context.Context, *checksapi.Repo) error { return nil }

// loadedOptions is the settings that the size check of testModules ran with.
var loadedOptions *sampleOptions

func runSize(_ context.Context, _ *checksapi.Repo, o sampleOptions) error {
	loadedOptions = &o
	return nil
}

// optionsOf runs the enabled size check c and returns the settings it ran with.
func optionsOf(t *testing.T, c checksapi.Check) *sampleOptions {
	t.Helper()
	loadedOptions = nil
	if err := c.Run(context.Background(), checksapi.NewRepo(t.TempDir(), c.Name)); err != nil {
		t.Fatal(err)
	}
	return loadedOptions
}

// docsHookOptions are the hook settings that the docs module bound.
var docsHookOptions *hookOptions

// testModules registers, in order, gh with three checks and a hook, docs with a
// check, a hook and hook settings, bare, which has nothing, and quiet, a module
// that is off by default.
func testModules(cfg setting.Config) *modules.Registry {
	preToolUse := hooktest.Targeting{{Agent: "claude", Event: claudePreToolUse}}
	r := modules.NewRegistry(hooktest.Agents(), cfg)
	hooktest.Module{
		Name: "gh",
		Checks: func(src setting.Source) []checksapi.Check {
			return []checksapi.Check{
				checksapi.Plain(src, "pr-title", "", run),
				checksapi.Plain(src, "labels", "", run),
				checksapi.New(src, "size", "", defaultSampleOptions(), runSize),
			}
		},
		Hooks: []common.Hook{preToolUse},
	}.Register(r)
	modules.WithHookSettings(r, "docs", true, defaultHookOptions(), func(src setting.Source, s *hookOptions) {
		docsHookOptions = s
		r.AddCheck(checksapi.Plain(src, "links", "", run))
		r.AddHook(src, preToolUse)
	})
	hooktest.Module{Name: "bare"}.Register(r)
	hooktest.Module{
		Name: "quiet",
		Off:  true,
		Checks: func(src setting.Source) []checksapi.Check {
			return []checksapi.Check{checksapi.Plain(src, "check", "", run)}
		},
		Hooks: []common.Hook{preToolUse},
	}.Register(r)
	return r
}

// writeConfig returns a directory whose .wat.json holds config, or no file when
// config is empty.
func writeConfig(t *testing.T, config string) string {
	t.Helper()
	dir := t.TempDir()
	if config != "" {
		if err := os.WriteFile(filepath.Join(dir, ".wat.json"), []byte(config), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// load reads and validates the configuration config, which is the content of
// .wat.json, against testModules.
func load(t *testing.T, config string) (*modules.Registry, *File, error) {
	t.Helper()
	docsHookOptions = nil
	file, err := Read(writeConfig(t, config), DefaultDeps())
	if err != nil {
		return nil, nil, err
	}
	r := testModules(file)
	if err := file.Validate(); err != nil {
		return nil, file, err
	}
	return r, file, nil
}

// mustLoad returns the registry of the configuration and fails the test if the
// configuration is invalid.
func mustLoad(t *testing.T, config string) *modules.Registry {
	t.Helper()
	r, _, err := load(t, config)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return r
}

// enabled lists the "module/check" names of the enabled checks of r.
func enabled(r *modules.Registry) []string {
	var out []string
	for _, c := range r.Checks() {
		if c.Enabled() {
			out = append(out, c.Name)
		}
	}
	return out
}

// sizeCheckOf returns the size check of the gh module of r, enabled or not.
func sizeCheckOf(t *testing.T, r *modules.Registry) checksapi.Check {
	t.Helper()
	i := slices.IndexFunc(r.Checks(), func(c checksapi.Check) bool { return c.Name == ghSize })
	if i < 0 {
		t.Fatal("module gh has no check size")
	}
	return r.Checks()[i]
}

// Names of checks that tests of the loader refer to.
const (
	ghPRTitle = "gh/pr-title"
	ghLabels  = "gh/labels"
	ghSize    = "gh/size"
	docsLinks = "docs/links"
)

// ghAndDocsChecks are the checks of a project that switches nothing off.
var ghAndDocsChecks = []string{ghPRTitle, ghLabels, ghSize, docsLinks}

// ghOff is a configuration that switches the gh module off.
const ghOff = `{"gh": {"enabled": false}}`

func TestLoad(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   []string
	}{
		{name: "no file reads as the defaults", config: "", want: ghAndDocsChecks},
		{name: "an empty object", config: "{}", want: ghAndDocsChecks},
		{name: "a module the file omits keeps its default state", config: `{"gh": {}}`, want: ghAndDocsChecks},
		{name: "a module switched off takes its checks", config: ghOff, want: []string{docsLinks}},
		{name: "a module that is off by default, switched on", config: `{"quiet": {"enabled": true}}`, want: append(slices.Clone(ghAndDocsChecks), "quiet/check")},
		{name: "a module that is off by default, switched off again", config: `{"quiet": {"enabled": false}}`, want: ghAndDocsChecks},
		{name: "a check the file omits is on", config: `{"gh": {"labels": {}}}`, want: ghAndDocsChecks},
		{name: "a check switched off", config: `{"gh": {"labels": {"enabled": false}}}`, want: []string{ghPRTitle, ghSize, docsLinks}},
		{name: "a check switched on explicitly", config: `{"gh": {"labels": {"enabled": true}}}`, want: ghAndDocsChecks},
		{name: "a check of a module that is off by default needs the module", config: `{"quiet": {"check": {"enabled": true}}}`, want: ghAndDocsChecks},
		{name: "checks come out in module order, not file order", config: `{"docs": {}, "gh": {"size": {"enabled": false}}}`, want: []string{ghPRTitle, ghLabels, docsLinks}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := mustLoad(t, tt.config)
			if got := enabled(r); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("enabled checks = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoad_everyModuleRegistersWhetherOrNotItIsEnabled(t *testing.T) {
	r, _, err := load(t, ghOff)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, c := range r.Checks() {
		names = append(names, c.Name)
	}
	if want := append(slices.Clone(ghAndDocsChecks), "quiet/check"); !reflect.DeepEqual(names, want) {
		t.Fatalf("checks = %q, want every check registered, enabled or not: %q", names, want)
	}
	if check := sizeCheckOf(t, r); check.Enabled() || optionsOf(t, check) != nil {
		t.Fatal("a check of a disabled module must be listed, disabled and do nothing")
	}
}

func TestLoad_hooksOfDisabledModulesAreDropped(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   int
	}{
		{name: "the defaults", config: "{}", want: 2},
		{name: "gh switched off", config: ghOff, want: 1},
		{name: "both off", config: `{"gh": {"enabled": false}, "docs": {"enabled": false}}`},
		{name: "a module that is off by default, switched on", config: `{"quiet": {"enabled": true}}`, want: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := mustLoad(t, tt.config)
			if got := len(r.Hooks()); got != tt.want {
				t.Fatalf("%d hooks, want %d", got, tt.want)
			}
		})
	}
}

func TestLoad_checkSettings(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   sampleOptions
	}{
		{name: "no key leaves the defaults", config: `{"gh": {"size": {"enabled": true}}}`, want: sampleOptions{Limit: 10, Names: []string{}, Plain: "p"}},
		{name: "a key the file omits keeps its default", config: `{"gh": {"size": {"limit": 3}}}`, want: sampleOptions{Limit: 3, Names: []string{}, Plain: "p"}},
		{name: "keys replace their defaults", config: `{"gh": {"size": {"limit": 0, "names": ["a", "b"]}}}`, want: sampleOptions{Limit: 0, Names: []string{"a", "b"}, Plain: "p"}},
		{name: "a switched-off check keeps its settings", config: `{"gh": {"size": {"enabled": false, "limit": 3}}}`, want: sampleOptions{Limit: 3, Names: []string{}, Plain: "p"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, file, err := load(t, tt.config)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			got := file.sources["gh"].checks[2].settings
			if !reflect.DeepEqual(got, &tt.want) {
				t.Fatalf("settings = %+v, want %+v", got, tt.want)
			}
		})
	}
	t.Run("the check runs with them", func(t *testing.T) {
		r, _, err := load(t, `{"gh": {"size": {"limit": 3}}}`)
		if err != nil {
			t.Fatal(err)
		}
		check := sizeCheckOf(t, r)
		if opts := optionsOf(t, check); !check.Enabled() || opts == nil || opts.Limit != 3 {
			t.Fatalf("size ran with %+v enabled %t, want limit 3", opts, check.Enabled())
		}
	})
	t.Run("each load starts from fresh defaults", func(t *testing.T) {
		const config = `{"gh": {"size": {"limit": 3}}}`
		first, _, _ := load(t, config)
		second, _, _ := load(t, config)
		if optionsOf(t, sizeCheckOf(t, first)) == optionsOf(t, sizeCheckOf(t, second)) {
			t.Fatal("two loads share one settings value")
		}
	})
}

func TestLoad_hookSettings(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   hookOptions
	}{
		{name: "no hooks object", config: "{}", want: defaultHookOptions()},
		{name: "a partial hooks object merges", config: `{"docs": {"hooks": {"base": "dev"}}}`, want: hookOptions{Base: "dev", Globs: []string{"a"}, Entries: defaultHookOptions().Entries}},
		{name: "an array replaces the default", config: `{"docs": {"hooks": {"globs": []}}}`, want: hookOptions{Base: mainBranch, Globs: []string{}, Entries: defaultHookOptions().Entries}},
		{name: "new elements start from zero values", config: `{"docs": {"hooks": {"entries": [{"glob": "z"}]}}}`, want: hookOptions{Base: mainBranch, Globs: []string{"a"}, Entries: []hookEntry{{Glob: "z"}}}},
		{name: "a disabled module still binds them", config: `{"docs": {"enabled": false, "hooks": {"base": "dev"}}}`, want: hookOptions{Base: "dev", Globs: []string{"a"}, Entries: defaultHookOptions().Entries}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := load(t, tt.config); err != nil {
				t.Fatalf("Load: %v", err)
			}
			if !reflect.DeepEqual(*docsHookOptions, tt.want) {
				t.Fatalf("hook settings = %+v, want %+v", *docsHookOptions, tt.want)
			}
		})
	}
}

func TestRead_errors(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   string
	}{
		{name: "invalid JSON", config: `{"gh": `, want: `.wat.json: jsontext: unexpected EOF within "/gh" after offset 7`},
		{name: "an empty file", config: " ", want: ".wat.json: jsontext: unexpected EOF after offset 1"},
		{name: "not an object", config: `[]`, want: ".wat.json: want an object, got an array"},
		{name: "null", config: `null`, want: ".wat.json: want an object, got null"},
		{name: "a repeated module", config: `{"gh": {}, "gh": {}}`, want: `.wat.json: jsontext: duplicate object member name "gh"`},
		{name: "a repeated key inside a module", config: `{"gh": {"size": {"limit": 1, "limit": 2}}}`, want: `.wat.json: jsontext: duplicate object member name "limit" within "/gh/size"`},
		{name: "trailing text", config: `{} x`, want: ".wat.json: jsontext: invalid character 'x' after top-level value after offset 3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Read(writeConfig(t, tt.config), DefaultDeps())
			if err == nil || err.Error() != tt.want {
				t.Fatalf("Read error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestRead_readError(t *testing.T) {
	deps := Deps{ReadFile: func(string) ([]byte, error) { return nil, os.ErrPermission }}
	_, err := Read(t.TempDir(), deps)
	if err == nil || !strings.HasPrefix(err.Error(), "read ") {
		t.Fatalf("Read error = %v, want a read error", err)
	}
}

func TestRead_missingFileIsAnEmptyObject(t *testing.T) {
	deps := Deps{ReadFile: func(string) ([]byte, error) { return nil, os.ErrNotExist }}
	file, err := Read(t.TempDir(), deps)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Validate(); err != nil {
		t.Fatalf("Validate of no module = %v", err)
	}
}

func TestLoad_noModules(t *testing.T) {
	file, err := Read(writeConfig(t, `{"gh": {}}`), DefaultDeps())
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Validate(); err == nil || err.Error() != `.wat.json: no module named "gh"` {
		t.Fatalf("Validate = %v, want gh unknown", err)
	}
}

func TestLoad_activeHookEvents(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   []string
	}{
		{name: "an enabled module's hooks are active", config: "{}", want: []string{claudePreToolUse}},
		{name: "every hook module switched off", config: `{"gh": {"enabled": false}, "docs": {"enabled": false}}`},
		{name: "one left on", config: ghOff, want: []string{claudePreToolUse}},
		{name: "a module that is off by default adds a target when switched on", config: `{"gh": {"enabled": false}, "docs": {"enabled": false}, "quiet": {"enabled": true}}`, want: []string{claudePreToolUse}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := mustLoad(t, tt.config)
			if got := eventsOf(r); !slices.Equal(got, tt.want) {
				t.Fatalf("Claude events = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFile_Module_asksTwice(t *testing.T) {
	file, err := Read(writeConfig(t, ghOff), DefaultDeps())
	if err != nil {
		t.Fatal(err)
	}
	first, second := file.Module("gh", true), file.Module("gh", true)
	if first != second || first.Enabled() || len(file.order) != 1 {
		t.Fatalf("a module that asks twice must get its first Source: %v, %v, enabled %t, %d modules", first, second, first.Enabled(), len(file.order))
	}
}
