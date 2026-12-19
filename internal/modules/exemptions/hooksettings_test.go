package exemptions

import (
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
)

func TestSettings_defaultsProtectWat(t *testing.T) {
	s := defaultHookSettings()
	if err := s.Validate(); err != nil {
		t.Fatalf("Validate of the defaults = %v, want nil", err)
	}
	if s.Base != mainBranch || s.Cite != "" {
		t.Errorf("base = %q, cite = %q, want main and empty", s.Base, s.Cite)
	}
	wantGlobs := []string{watConfig, claudeSettings, ".github/hooks/wat.json", ".cursor/hooks.json"}
	var globs []string
	for _, c := range s.Config {
		globs = append(globs, c.Glob)
	}
	if !reflect.DeepEqual(globs, wantGlobs) {
		t.Errorf("config globs = %q, want %q", globs, wantGlobs)
	}
	if want := []string{`"enabled"\s*:\s*false`}; !reflect.DeepEqual(s.Weakening, want) {
		t.Errorf("weakening = %q, want %q", s.Weakening, want)
	}
	if s.Config[0].Compare != compareLines {
		t.Errorf("the entry of %s compares %q, want %q", watConfig, s.Config[0].Compare, compareLines)
	}
}

func TestSettings_defaultsAreNew(t *testing.T) {
	s := defaultHookSettings()
	s.Weakening[0], s.Config[0].Glob = "x", "x"
	if again := defaultHookSettings(); again.Weakening[0] == "x" || again.Config[0].Glob == "x" {
		t.Fatal("defaultHookSettings shares its arrays between calls")
	}
}

func TestSettings_Validate(t *testing.T) {
	config := func(entries ...configEntry) hookSettings { return hookSettings{Base: mainBranch, Config: entries} }
	tests := []struct {
		name     string
		settings hookSettings
		wantErr  []string
	}{
		{name: "a JavaScript repository", settings: hookSettings{Base: mainBranch, Code: []string{"*.js", "*.ts"}, Inline: []string{"@ts-(ignore|expect-error|nocheck)"}, SkipLists: []string{`\bignores\s*:`}}},
		{name: "an empty base", settings: hookSettings{}, wantErr: []string{"base: must not be empty"}},
		{name: "a lookahead is not RE2", settings: hookSettings{Base: mainBranch, Inline: []string{"a(?=b)"}}, wantErr: []string{`inline: bad pattern "a(?=b)"`}},
		{name: "a backreference is not RE2", settings: hookSettings{Base: mainBranch, Weakening: []string{`(a)\1`}}, wantErr: []string{"weakening: bad pattern"}},
		{name: "a bad skip list pattern", settings: hookSettings{Base: mainBranch, SkipLists: []string{"("}}, wantErr: []string{"skipLists: bad pattern"}},
		{name: "a bad code glob", settings: hookSettings{Base: mainBranch, Code: []string{"a/[b"}}, wantErr: []string{`code: bad glob "a/[b"`}},
		{name: "a bad protected glob", settings: hookSettings{Base: mainBranch, Protected: []string{"["}}, wantErr: []string{`protectedFiles: bad glob "["`}},
		{name: "a config entry without a glob", settings: config(configEntry{}), wantErr: []string{"config[1].glob: must not be empty"}},
		{name: "a bad config glob", settings: config(configEntry{Glob: "["}), wantErr: []string{`config[1].glob: bad glob "["`}},
		{name: "an unknown compare", settings: config(configEntry{Glob: "a", Compare: "words"}), wantErr: []string{`config[1].compare: must be "quoted" or "lines", not "words"`}},
		{name: "both compare values", settings: config(configEntry{Glob: "a", Compare: compareQuoted}, configEntry{Glob: "b", Compare: compareLines})},
		{name: "a bad protect pattern", settings: config(configEntry{Glob: "a"}, configEntry{Glob: "b", Protect: "["}), wantErr: []string{"config[2].protect: bad pattern"}},
		{name: "every problem is reported", settings: hookSettings{Inline: []string{"("}}, wantErr: []string{"base: must not be empty", "inline: bad pattern"}},
	}
	for _, tt := range tests {
		consenttest.AssertValidate(t, tt.name, tt.settings.Validate(), tt.wantErr)
	}
}

func TestNewRule_rejectsWhatValidateWould(t *testing.T) {
	if _, err := newRule(&hookSettings{Inline: []string{"("}}); err == nil {
		t.Error("newRule with a bad inline pattern = nil error")
	}
	if _, err := newRule(&hookSettings{Config: []configEntry{{Glob: "a", Protect: "("}}}); err == nil {
		t.Error("newRule with a bad protect pattern = nil error")
	}
}
