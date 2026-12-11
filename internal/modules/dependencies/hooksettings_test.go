package dependencies

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
	"github.com/sviatsviatsviat/wat/internal/settings/settingstest"
)

func TestSettings_defaultsAreEmpty(t *testing.T) {
	defaults := defaultHookSettings()
	if _, err := settingstest.Read("dependencies.hooks", defaultHookSettings(), ""); err != nil {
		t.Fatalf("Read of no table: %v", err)
	}
	if defaults.Cite != "" || len(defaults.Commands) != 0 || len(defaults.Manifest) != 0 {
		t.Errorf("defaults = %+v, want everything empty", defaults)
	}
}

func TestSettings_Validate(t *testing.T) {
	tests := []struct {
		name    string
		table   string
		wantErr []string
	}{
		{name: "the examples", table: `{"manifest": [{"glob": "package.json", "json-keys": ["dependencies", "devDependencies"]}, {"glob": "go.mod", "line": "^\\s*([\\w.]+)\\s+v"}]}`},
		{name: "a lookahead is not RE2", table: `{"commands": ["a(?!b)"]}`, wantErr: []string{`dependencies.hooks.commands: bad pattern "a(?!b)"`}},
		{name: "a manifest without a glob", table: `{"manifest": [{"json-keys": ["dependencies"]}]}`, wantErr: []string{"dependencies.hooks.manifest[1].glob: must not be empty"}},
		{name: "a bad glob", table: `{"manifest": [{"glob": "[", "json-keys": ["dependencies"]}]}`, wantErr: []string{`dependencies.hooks.manifest[1].glob: bad glob "["`}},
		{name: "neither json-keys nor line", table: `{"manifest": [{"glob": "go.mod"}]}`, wantErr: []string{"dependencies.hooks.manifest[1]: set json-keys or line"}},
		{name: "both json-keys and line", table: `{"manifest": [{"glob": "go.mod", "json-keys": ["a"], "line": "(a)"}]}`, wantErr: []string{"dependencies.hooks.manifest[1]: set json-keys or line, not both"}},
		{name: "a bad line pattern", table: `{"manifest": [{"glob": "go.mod", "line": "("}]}`, wantErr: []string{`dependencies.hooks.manifest[1].line: bad pattern "("`}},
		{name: "a line pattern without a group", table: `{"manifest": [{"glob": "go.mod", "line": "^require"}]}`, wantErr: []string{"dependencies.hooks.manifest[1].line: pattern", "has no group"}},
		{
			name:    "every problem is reported",
			table:   `{"commands": ["("], "manifest": [{"glob": "go.mod"}, {"glob": "[", "line": "(a)"}]}`,
			wantErr: []string{"dependencies.hooks.commands: bad pattern", "dependencies.hooks.manifest[1]: set json-keys or line", `dependencies.hooks.manifest[2].glob: bad glob "["`},
		},
	}
	for _, tt := range tests {
		_, err := settingstest.Read("dependencies.hooks", defaultHookSettings(), tt.table)
		consenttest.AssertValidate(t, tt.name, err, tt.wantErr)
	}
}
