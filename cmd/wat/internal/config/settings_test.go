package config

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

const (
	rulesKey        = "rules"
	errNestedCompar = "unknown key checks.nested.rules[1].compar"
	hooksHeader     = "[hooks]\n"
	bogusMode       = "bogus"
	errModeBogus    = "hooks.mode: must not be bogus"
	unknownHooks    = "unknown key hooks"
)

type sampleRule struct {
	Name string
	Max  int64
}

func bindSampleRule(b *setting.Binder, r *sampleRule) {
	b.String("name", &r.Name, "", "")
	b.Int("max", &r.Max, 0, "")
}

// sampleSettings are the hook settings of the gh module of settingsModules.
type sampleSettings struct {
	Mode  string
	Paths []string
	Rules []sampleRule
}

func (s *sampleSettings) Bind(b *setting.Binder) {
	b.String("mode", &s.Mode, "lax", "How strict\nto be.", func(v string) error {
		if v == bogusMode {
			return errors.New("must not be bogus")
		}
		return nil
	})
	b.Strings("paths", &s.Paths, []string{}, "Paths to skip.")
	setting.Tables(b, rulesKey, &s.Rules, []sampleRule{}, "", bindSampleRule)
}

func newSampleSettings() setting.Settings { return setting.New[sampleSettings]() }

// defaultSettings returns the defaults of sampleSettings with each of edit
// applied.
func defaultSettings(edit ...func(*sampleSettings)) *sampleSettings {
	s := &sampleSettings{Mode: "lax", Paths: []string{}, Rules: []sampleRule{}}
	for _, e := range edit {
		e(s)
	}
	return s
}

// bogusDefaults has a default that its own check rejects.
type bogusDefaults struct{ Mode string }

func (s *bogusDefaults) Bind(b *setting.Binder) {
	b.String("mode", &s.Mode, bogusMode, "", func(v string) error {
		if v == bogusMode {
			return errors.New("must not be bogus")
		}
		return nil
	})
}

// settingsModules is testModules with hook settings on gh.
func settingsModules() []modules.Module {
	mods := testModules()
	mods[0].Settings = newSampleSettings
	return mods
}

func loadSettings(t *testing.T, mods []modules.Module, files map[string]string) (*Config, error) {
	t.Helper()
	return Load(writeFiles(t, files), mods, DefaultDeps())
}

func TestLoad_settings(t *testing.T) {
	tests := []struct {
		name string
		file string
		want *sampleSettings
	}{
		{name: "no hooks table leaves the defaults", file: enableLabels, want: defaultSettings()},
		{name: "an empty hooks table leaves the defaults", file: hooksHeader, want: defaultSettings()},
		{name: "a key absent keeps its default", file: hooksHeader + "mode = \"strict\"\n", want: defaultSettings(func(s *sampleSettings) { s.Mode = "strict" })},
		{
			name: "keys replace their defaults, whatever the checks say",
			file: "[checks.size]\nenabled = false\n" + hooksHeader + "paths = [\"a\", \"b\"]\n",
			want: defaultSettings(func(s *sampleSettings) { s.Paths = []string{"a", "b"} }),
		},
		{
			name: "an array of tables decodes",
			file: "[[hooks.rules]]\nname = \"a\"\nmax = 2\n[[hooks.rules]]\nname = \"b\"\n",
			want: defaultSettings(func(s *sampleSettings) { s.Rules = []sampleRule{{Name: "a", Max: 2}, {Name: "b"}} }),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := loadSettings(t, settingsModules(), map[string]string{ghTOML: tt.file})
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if got := cfg.Modules[0].Settings; !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Settings = %+v, want %+v", got, tt.want)
			}
		})
	}

	t.Run("a module without Settings has none", func(t *testing.T) {
		cfg, err := loadSettings(t, settingsModules(), map[string]string{docsTOML: ""})
		if err != nil {
			t.Fatal(err)
		}
		if got := cfg.Modules[0].Settings; got != nil {
			t.Fatalf("Settings = %+v, want nil", got)
		}
	})
	t.Run("each load starts from fresh defaults", func(t *testing.T) {
		files := map[string]string{ghTOML: ""}
		first, _ := loadSettings(t, settingsModules(), files)
		second, _ := loadSettings(t, settingsModules(), files)
		if first.Modules[0].Settings == second.Modules[0].Settings {
			t.Fatal("two loads share one settings value")
		}
	})
}

func TestLoad_settingsErrors(t *testing.T) {
	badDefaults := settingsModules()
	badDefaults[0].Settings = func() setting.Settings { return setting.New[bogusDefaults]() }
	tests := []struct {
		name string
		mods []modules.Module
		file string
		want []string
	}{
		{name: "key misspelled", mods: settingsModules(), file: hooksHeader + "mod = \"x\"\n", want: []string{ghTOMLErrPrefix, "unknown key hooks.mod"}},
		{name: "key misspelled in case", mods: settingsModules(), file: hooksHeader + "Mode = \"x\"\n", want: []string{ghTOMLErrPrefix, "unknown key hooks.Mode"}},
		{name: "hooks table spelled with a capital", mods: settingsModules(), file: "[Hooks]\nmode = \"x\"\n", want: []string{ghTOMLErrPrefix, "unknown key Hooks"}},
		{name: "key misspelled in an array of tables", mods: settingsModules(), file: "[[hooks.rules]]\nname = \"a\"\nmx = 2\n", want: []string{ghTOMLErrPrefix, "unknown key hooks.rules[1].mx"}},
		{name: "key misspelled in a later array element", mods: settingsModules(), file: "[[hooks.rules]]\nname = \"a\"\n[[hooks.rules]]\nNAME = \"b\"\n", want: []string{ghTOMLErrPrefix, "unknown key hooks.rules[2].NAME"}},
		{name: "wrong type", mods: settingsModules(), file: hooksHeader + "mode = 3\n", want: []string{ghTOMLErrPrefix, "hooks.mode: want a string, got an integer"}},
		{name: "rejected by a check", mods: settingsModules(), file: hooksHeader + "mode = \"bogus\"\n", want: []string{ghTOMLErrPrefix, errModeBogus}},
		{name: "defaults rejected by a check", mods: badDefaults, file: "", want: []string{ghTOMLErrPrefix, errModeBogus}},
		{
			name: "settings problems are collected with the checks'",
			mods: settingsModules(),
			file: "[checks.labels]\n" + hooksHeader + "mode = \"bogus\"\n",
			want: []string{`checks.labels: enabled is required; ` + errModeBogus},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := loadSettings(t, tt.mods, map[string]string{ghTOML: tt.file})
			if err == nil {
				t.Fatal("Load = nil error, want error")
			}
			for _, want := range tt.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not contain %q", err, want)
				}
			}
		})
	}
}

func TestLoad_hooksTableWithoutSettings(t *testing.T) {
	for _, file := range []string{hooksHeader, "[hooks.guard]\nenabled = true\n", "[[hooks.guard]]\n"} {
		_, err := loadSettings(t, testModules(), map[string]string{ghTOML: file})
		if err == nil || !strings.Contains(err.Error(), unknownHooks) {
			t.Fatalf("Load(%q) error = %v, want %q", file, err, unknownHooks)
		}
	}
}

// nestedOptions are the settings of the nested check of nestedModules: an
// array of tables.
type nestedOptions struct{ Rules []nestedLimit }

type nestedLimit struct{ Glob, Compare string }

func (o *nestedOptions) Bind(b *setting.Binder) {
	setting.Tables(b, rulesKey, &o.Rules, []nestedLimit{}, "", func(b *setting.Binder, l *nestedLimit) {
		b.String("glob", &l.Glob, "", "")
		b.String("compare", &l.Compare, "", "")
	})
}

func nestedModules() []modules.Module {
	mods := testModules()
	mods[0].Checks = append(mods[0].Checks, checksapi.New("nested", "", func(context.Context, *checksapi.Repo, *nestedOptions) error { return nil }))
	return mods
}

func TestLoad_nestedOptionKeys(t *testing.T) {
	const head = "[checks.nested]\nenabled = true\n"
	valid := []string{
		head,
		head + "[[checks.nested.rules]]\nglob = \"a\"\ncompare = \"lines\"\n[[checks.nested.rules]]\nglob = \"b\"\n",
		head + "rules = [{ glob = \"a\" }]\n",
	}
	for _, file := range valid {
		if _, err := loadSettings(t, nestedModules(), map[string]string{ghTOML: file}); err != nil {
			t.Errorf("Load(%q): %v", file, err)
		}
	}
	tests := []struct {
		name, file, want string
	}{
		{"typo in an array of tables", head + "[[checks.nested.rules]]\nglob = \"a\"\ncompar = \"lines\"\n", errNestedCompar},
		{"typo in a later element", head + "[[checks.nested.rules]]\nglob = \"a\"\n[[checks.nested.rules]]\nGlob = \"b\"\n", "unknown key checks.nested.rules[2].Glob"},
		{"typo in an inline array of tables", head + "rules = [{ glob = \"a\", compar = \"lines\" }]\n", errNestedCompar},
		{"typo in a disabled check", "[checks.nested]\nenabled = false\n[[checks.nested.rules]]\ncompar = \"lines\"\n", errNestedCompar},
		{"a table where an array of tables belongs", head + "[checks.nested.rules]\nglob = \"a\"\n", "checks.nested.rules: want an array of tables, got a table"},
		{"a value that is not a table in the array", head + "rules = [\"a\"]\n", "checks.nested.rules: want an array of tables, got an array"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := loadSettings(t, nestedModules(), map[string]string{ghTOML: tt.file})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Load error = %v, want %q", err, tt.want)
			}
		})
	}
}
