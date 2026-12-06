package config

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules"
)

const (
	hooksHeader   = "[hooks]\n"
	bogusMode     = "bogus"
	errModeBogus  = "hooks: mode must not be bogus"
	unknownHooks  = "unknown key hooks"
	settingsError = "hooks: "
)

type sampleRule struct {
	Name string `toml:"name"`
	Max  int    `toml:"max"`
}

// sampleSettings are the hook settings of the gh module of settingsModules.
type sampleSettings struct {
	Mode  string       `toml:"mode" doc:"How strict\nto be."`
	Paths []string     `toml:"paths" doc:"Paths to skip."`
	Rules []sampleRule `toml:"rules"`
}

func newSampleSettings() any { return defaultSettings() }

// defaultSettings returns the defaults of sampleSettings with each of edit
// applied.
func defaultSettings(edit ...func(*sampleSettings)) *sampleSettings {
	s := &sampleSettings{Mode: "lax", Paths: []string{}, Rules: []sampleRule{}}
	for _, e := range edit {
		e(s)
	}
	return s
}

// Validate rejects the bogus mode.
func (s *sampleSettings) Validate() error {
	if s.Mode == bogusMode {
		return errors.New("mode must not be bogus")
	}
	return nil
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
	notStruct := settingsModules()
	notStruct[0].Settings = func() any { return sampleSettings{} }
	badDefaults := settingsModules()
	badDefaults[0].Settings = func() any { return &sampleSettings{Mode: bogusMode} }
	tests := []struct {
		name string
		mods []modules.Module
		file string
		want []string
	}{
		{name: "key misspelled", mods: settingsModules(), file: hooksHeader + "mod = \"x\"\n", want: []string{ghTOMLErrPrefix, "unknown key hooks.mod"}},
		{name: "key misspelled in case", mods: settingsModules(), file: hooksHeader + "Mode = \"x\"\n", want: []string{ghTOMLErrPrefix, "unknown key hooks.Mode"}},
		{name: "hooks table spelled with a capital", mods: settingsModules(), file: "[Hooks]\nmode = \"x\"\n", want: []string{ghTOMLErrPrefix, "unknown key Hooks"}},
		{name: "wrong type", mods: settingsModules(), file: hooksHeader + "mode = 3\n", want: []string{ghTOMLErrPrefix, settingsError, "mode"}},
		{name: "rejected by Validate", mods: settingsModules(), file: hooksHeader + "mode = \"bogus\"\n", want: []string{ghTOMLErrPrefix, errModeBogus}},
		{name: "defaults rejected by Validate", mods: badDefaults, file: "", want: []string{ghTOMLErrPrefix, errModeBogus}},
		{name: "settings that are not a pointer to a struct", mods: notStruct, file: "", want: []string{ghTOMLErrPrefix, "module gh Settings must return a pointer to a struct"}},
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
