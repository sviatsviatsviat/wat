package guard

import (
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/rules/rulestest"
)

func TestSettings_defaultsProtectWat(t *testing.T) {
	s := defaultExemptionSettings()
	if err := s.Validate(); err != nil {
		t.Fatalf("Validate of the defaults = %v, want nil", err)
	}
	if !s.Enabled || s.Cite != "" {
		t.Errorf("enabled = %t, cite = %q, want the check on and no cite", s.Enabled, s.Cite)
	}
	if want := []configEntry{{Glob: watConfig, Compare: compareLines}}; !reflect.DeepEqual(s.Config, want) {
		t.Errorf("config = %+v, want %+v", s.Config, want)
	}
	if want := []string{`"enabled"\s*:\s*false`}; !reflect.DeepEqual(s.Weakening, want) {
		t.Errorf("weakening = %q, want %q", s.Weakening, want)
	}
}

func TestSettings_defaultsAreNew(t *testing.T) {
	s := defaultExemptionSettings()
	s.Weakening[0], s.Config[0].Glob = "x", "x"
	if again := defaultExemptionSettings(); again.Weakening[0] == "x" || again.Config[0].Glob == "x" {
		t.Fatal("defaultExemptionSettings shares its arrays between calls")
	}
}

func TestSettings_Validate(t *testing.T) {
	config := func(entries ...configEntry) exemptionSettings { return exemptionSettings{Config: entries} }
	tests := []struct {
		name     string
		settings exemptionSettings
		wantErr  []string
	}{
		{name: "a JavaScript repository", settings: exemptionSettings{Code: []string{"*.js", "*.ts"}, Inline: []string{"@ts-(ignore|expect-error|nocheck)"}, SkipLists: []string{`\bignores\s*:`}}},
		{name: "empty settings", settings: exemptionSettings{}},
		{name: "a lookahead is not RE2", settings: exemptionSettings{Inline: []string{"a(?=b)"}}, wantErr: []string{`inline: bad pattern "a(?=b)"`}},
		{name: "a backreference is not RE2", settings: exemptionSettings{Weakening: []string{`(a)\1`}}, wantErr: []string{"weakening: bad pattern"}},
		{name: "a bad skip list pattern", settings: exemptionSettings{SkipLists: []string{"("}}, wantErr: []string{"skipLists: bad pattern"}},
		{name: "a bad code glob", settings: exemptionSettings{Code: []string{"a/[b"}}, wantErr: []string{`code: bad glob "a/[b"`}},
		{name: "a bad protected glob", settings: exemptionSettings{Protected: []string{"["}}, wantErr: []string{`protectedFiles: bad glob "["`}},
		{name: "a config entry without a glob", settings: config(configEntry{}), wantErr: []string{"config[1].glob: must not be empty"}},
		{name: "a bad config glob", settings: config(configEntry{Glob: "["}), wantErr: []string{`config[1].glob: bad glob "["`}},
		{name: "an unknown compare", settings: config(configEntry{Glob: "a", Compare: "words"}), wantErr: []string{`config[1].compare: must be "quoted" or "lines", not "words"`}},
		{name: "both compare values", settings: config(configEntry{Glob: "a", Compare: compareQuoted}, configEntry{Glob: "b", Compare: compareLines})},
		{name: "a bad protect pattern", settings: config(configEntry{Glob: "a"}, configEntry{Glob: "b", Protect: "["}), wantErr: []string{"config[2].protect: bad pattern"}},
		{name: "every problem is reported", settings: exemptionSettings{Inline: []string{"("}, Protected: []string{"["}}, wantErr: []string{"inline: bad pattern", "protectedFiles: bad glob"}},
	}
	for _, tt := range tests {
		rulestest.AssertValidate(t, tt.name, tt.settings.Validate(), tt.wantErr)
	}
}

func TestNewRule_rejectsWhatValidateWould(t *testing.T) {
	if _, err := newRule(exemptionSettings{Inline: []string{"("}}); err == nil {
		t.Error("newRule with a bad inline pattern = nil error")
	}
	if _, err := newRule(exemptionSettings{Config: []configEntry{{Glob: "a", Protect: "("}}}); err == nil {
		t.Error("newRule with a bad protect pattern = nil error")
	}
}
