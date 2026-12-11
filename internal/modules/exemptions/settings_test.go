package exemptions

import (
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

func TestSettings_defaultsProtectWat(t *testing.T) {
	s := defaultSettings()
	if _, err := settingtest.Read("exemptions.hooks", defaultSettings(), ""); err != nil {
		t.Fatalf("Read of no table: %v", err)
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
	s := defaultSettings()
	s.Weakening[0], s.Config[0].Glob = "x", "x"
	if again := defaultSettings(); again.Weakening[0] == "x" || again.Config[0].Glob == "x" {
		t.Fatal("defaultSettings shares its arrays between calls")
	}
}

func TestSettings_Validate(t *testing.T) {
	tests := []struct {
		name    string
		table   string
		wantErr []string
	}{
		{name: "a JavaScript repository", table: `{"code": ["*.js", "*.ts"], "inline": ["@ts-(ignore|expect-error|nocheck)"], "skip-lists": ["\\bignores\\s*:"]}`},
		{name: "an empty base", table: `{"base": ""}`, wantErr: []string{"exemptions.hooks.base: must not be empty"}},
		{name: "a lookahead is not RE2", table: `{"inline": ["a(?=b)"]}`, wantErr: []string{`exemptions.hooks.inline: bad pattern "a(?=b)"`}},
		{name: "a backreference is not RE2", table: `{"weakening": ["(a)\\1"]}`, wantErr: []string{"exemptions.hooks.weakening: bad pattern"}},
		{name: "a bad skip list pattern", table: `{"skip-lists": ["("]}`, wantErr: []string{"exemptions.hooks.skip-lists: bad pattern"}},
		{name: "a bad code glob", table: `{"code": ["a/[b"]}`, wantErr: []string{`exemptions.hooks.code: bad glob "a/[b"`}},
		{name: "a bad ignore glob", table: `{"ignore-files": ["["]}`, wantErr: []string{`exemptions.hooks.ignore-files: bad glob "["`}},
		{name: "a config entry without a glob", table: `{"config": [{}]}`, wantErr: []string{"exemptions.hooks.config[1].glob: must not be empty"}},
		{name: "a bad config glob", table: `{"config": [{"glob": "["}]}`, wantErr: []string{`exemptions.hooks.config[1].glob: bad glob "["`}},
		{name: "an unknown compare", table: `{"config": [{"glob": "a", "compare": "words"}]}`, wantErr: []string{`exemptions.hooks.config[1].compare: must be "quoted" or "lines", not "words"`}},
		{name: "both compare values", table: `{"config": [{"glob": "a", "compare": "quoted"}, {"glob": "b", "compare": "lines"}]}`},
		{name: "a bad protect pattern", table: `{"config": [{"glob": "a"}, {"glob": "b", "protect": "["}]}`, wantErr: []string{"exemptions.hooks.config[2].protect: bad pattern"}},
		{name: "a typo inside a config entry", table: `{"config": [{"glob": "a", "protec": "x"}]}`, wantErr: []string{"unknown key exemptions.hooks.config[1].protec"}},
		{name: "a typo", table: `{"weaken": []}`, wantErr: []string{"unknown key exemptions.hooks.weaken"}},
		{name: "every problem is reported", table: `{"base": "", "inline": ["("]}`, wantErr: []string{"exemptions.hooks.base: must not be empty", "exemptions.hooks.inline: bad pattern"}},
	}
	for _, tt := range tests {
		_, err := settingtest.Read("exemptions.hooks", defaultSettings(), tt.table)
		consenttest.AssertValidate(t, tt.name, err, tt.wantErr)
	}
}

func TestSettings_configElementsStartFromZero(t *testing.T) {
	// The defaults' entries protect wat's hook commands; a file's own entry for
	// the same position must not inherit that.
	got, err := settingtest.Read("exemptions.hooks", defaultSettings(), `{"config": [{"glob": "a"}]}`)
	if err != nil || !reflect.DeepEqual(got.Config, []configEntry{{Glob: "a"}}) {
		t.Fatalf("config = %+v, %v, want the one entry with zero values", got.Config, err)
	}
}

func TestNewRule_rejectsWhatValidateWould(t *testing.T) {
	if _, err := newRule(&settings{Inline: []string{"("}}); err == nil {
		t.Error("newRule with a bad inline pattern = nil error")
	}
	if _, err := newRule(&settings{Config: []configEntry{{Glob: "a", Protect: "("}}}); err == nil {
		t.Error("newRule with a bad protect pattern = nil error")
	}
}
