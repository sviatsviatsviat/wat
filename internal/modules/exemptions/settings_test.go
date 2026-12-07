package exemptions

import (
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
	"github.com/sviatsviatsviat/wat/internal/setting"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

const (
	keyGlob    = "glob"
	keyCompare = "compare"
	keyInline  = "inline"
)

func TestNewSettings_defaultsProtectWat(t *testing.T) {
	s, ok := NewSettings().(*settings)
	if !ok {
		t.Fatalf("NewSettings returned %T, want *settings", NewSettings())
	}
	if err := settingtest.Read(NewSettings(), "hooks", nil); err != nil {
		t.Fatalf("Read of no table: %v", err)
	}
	if s.Base != mainBranch || s.Cite != "" {
		t.Errorf("base = %q, cite = %q, want main and empty", s.Base, s.Cite)
	}
	wantGlobs := []string{".wat/*.toml", claudeSettings, ".github/hooks/wat.json", ".cursor/hooks.json"}
	var globs []string
	for _, c := range s.Config {
		globs = append(globs, c.Glob)
	}
	if !reflect.DeepEqual(globs, wantGlobs) {
		t.Errorf("config globs = %q, want %q", globs, wantGlobs)
	}
	if NewSettings().(*settings) == s {
		t.Error("NewSettings returned a shared value")
	}
}

func TestSettings_Read(t *testing.T) {
	config := func(entries ...map[string]any) setting.Table {
		tables := make([]any, len(entries))
		for i, e := range entries {
			tables[i] = e
		}
		return setting.Table{"config": tables}
	}
	tests := []struct {
		name    string
		table   setting.Table
		wantErr []string
	}{
		{name: "a JavaScript repository", table: setting.Table{"code": []any{"*.js", "*.ts"}, keyInline: []any{`@ts-(ignore|expect-error|nocheck)`}, "skip-lists": []any{`\bignores\s*:`}}},
		{name: "an empty base", table: setting.Table{"base": ""}, wantErr: []string{"hooks.base: must not be empty"}},
		{name: "a lookahead is not RE2", table: setting.Table{keyInline: []any{`a(?=b)`}}, wantErr: []string{`hooks.inline: bad pattern "a(?=b)"`}},
		{name: "a backreference is not RE2", table: setting.Table{"weakening": []any{`(a)\1`}}, wantErr: []string{"hooks.weakening: bad pattern"}},
		{name: "a bad skip list pattern", table: setting.Table{"skip-lists": []any{`(`}}, wantErr: []string{"hooks.skip-lists: bad pattern"}},
		{name: "a bad code glob", table: setting.Table{"code": []any{"a/[b"}}, wantErr: []string{`hooks.code: bad glob "a/[b"`}},
		{name: "a bad ignore glob", table: setting.Table{"ignore-files": []any{"["}}, wantErr: []string{`hooks.ignore-files: bad glob "["`}},
		{name: "a config entry without a glob", table: config(map[string]any{}), wantErr: []string{"hooks.config[1].glob: must not be empty"}},
		{name: "a bad config glob", table: config(map[string]any{keyGlob: "["}), wantErr: []string{`hooks.config[1].glob: bad glob "["`}},
		{name: "an unknown compare", table: config(map[string]any{keyGlob: "a", keyCompare: "words"}), wantErr: []string{`hooks.config[1].compare: must be "quoted" or "lines", not "words"`}},
		{name: "both compare values", table: config(map[string]any{keyGlob: "a", keyCompare: "quoted"}, map[string]any{keyGlob: "b", keyCompare: "lines"})},
		{name: "a bad protect pattern", table: config(map[string]any{keyGlob: "a"}, map[string]any{keyGlob: "b", "protect": "["}), wantErr: []string{"hooks.config[2].protect: bad pattern"}},
		{name: "a typo inside a config entry", table: config(map[string]any{keyGlob: "a", "protec": "x"}), wantErr: []string{"unknown key hooks.config[1].protec"}},
		{name: "a typo", table: setting.Table{"weaken": []any{}}, wantErr: []string{"unknown key hooks.weaken"}},
		{name: "every problem is reported", table: setting.Table{"base": "", keyInline: []any{"("}}, wantErr: []string{"hooks.base: must not be empty", "hooks.inline: bad pattern"}},
	}
	for _, tt := range tests {
		consenttest.AssertValidate(t, tt.name, settingtest.Read(NewSettings(), "hooks", tt.table), tt.wantErr)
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
