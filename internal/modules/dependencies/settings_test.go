package dependencies

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
	"github.com/sviatsviatsviat/wat/internal/setting"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

const (
	keyGlob     = "glob"
	keyLine     = "line"
	keyJSONKeys = "json-keys"
)

func TestNewSettings_defaultsAreEmpty(t *testing.T) {
	defaults := NewSettings().(*settings)
	if err := settingtest.Read(NewSettings(), "hooks", nil); err != nil {
		t.Fatalf("Read of no table: %v", err)
	}
	if defaults.Cite != "" || len(defaults.Commands) != 0 || len(defaults.Manifest) != 0 {
		t.Errorf("defaults = %+v, want everything empty", defaults)
	}
	if NewSettings().(*settings) == defaults {
		t.Error("NewSettings returned a shared value")
	}
}

func TestSettings_Read(t *testing.T) {
	manifests := func(m ...map[string]any) setting.Table {
		tables := make([]any, len(m))
		for i, e := range m {
			tables[i] = e
		}
		return setting.Table{"manifest": tables}
	}
	keys := []any{"dependencies", "devDependencies"}
	tests := []struct {
		name    string
		table   setting.Table
		wantErr []string
	}{
		{name: "the examples", table: manifests(map[string]any{keyGlob: packageJSON, keyJSONKeys: keys}, map[string]any{keyGlob: goModFile, keyLine: goModLine})},
		{name: "a lookahead is not RE2", table: setting.Table{"commands": []any{`a(?!b)`}}, wantErr: []string{`hooks.commands: bad pattern "a(?!b)"`}},
		{name: "a manifest without a glob", table: manifests(map[string]any{keyJSONKeys: keys}), wantErr: []string{"hooks.manifest[1].glob: must not be empty"}},
		{name: "a bad glob", table: manifests(map[string]any{keyGlob: "[", keyJSONKeys: keys}), wantErr: []string{`hooks.manifest[1].glob: bad glob "["`}},
		{name: "neither json-keys nor line", table: manifests(map[string]any{keyGlob: goModFile}), wantErr: []string{"hooks.manifest[1]: set json-keys or line"}},
		{name: "both json-keys and line", table: manifests(map[string]any{keyGlob: goModFile, keyJSONKeys: keys, keyLine: goModLine}), wantErr: []string{"hooks.manifest[1]: set json-keys or line, not both"}},
		{name: "a bad line pattern", table: manifests(map[string]any{keyGlob: goModFile, keyLine: "("}), wantErr: []string{`hooks.manifest[1].line: bad pattern "("`}},
		{name: "a line pattern without a group", table: manifests(map[string]any{keyGlob: goModFile, keyLine: `^require`}), wantErr: []string{"hooks.manifest[1].line: pattern", "has no group"}},
		{name: "a typo inside a manifest", table: manifests(map[string]any{keyGlob: goModFile, keyLine: goModLine, "lines": "x"}), wantErr: []string{"unknown key hooks.manifest[1].lines"}},
		{name: "a typo", table: setting.Table{"command": []any{}}, wantErr: []string{"unknown key hooks.command"}},
		{
			name:    "every problem is reported",
			table:   setting.Table{"commands": []any{"("}, "manifest": []any{map[string]any{keyGlob: goModFile}, map[string]any{keyGlob: "[", keyLine: `(a)`}}},
			wantErr: []string{"hooks.commands: bad pattern", "hooks.manifest[1]: set json-keys or line", `hooks.manifest[2].glob: bad glob "["`},
		},
	}
	for _, tt := range tests {
		consenttest.AssertValidate(t, tt.name, settingtest.Read(NewSettings(), "hooks", tt.table), tt.wantErr)
	}
}
