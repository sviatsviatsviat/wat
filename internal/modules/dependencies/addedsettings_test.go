package dependencies

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/rules/rulestest"
)

func TestSettings_defaultsAreEmpty(t *testing.T) {
	defaults := defaultAddedSettings()
	if err := defaults.Validate(); err != nil {
		t.Fatalf("Validate of the defaults = %v, want nil", err)
	}
	if !defaults.Enabled || defaults.Cite != "" || len(defaults.Manifest) != 0 {
		t.Errorf("defaults = %+v, want the check on and everything empty", defaults)
	}
}

func TestSettings_Validate(t *testing.T) {
	manifest := func(entries ...manifestEntry) addedSettings { return addedSettings{Manifest: entries} }
	keys := []string{"require"}
	tests := []struct {
		name     string
		settings addedSettings
		wantErr  []string
	}{
		{name: "the examples", settings: manifest(manifestEntry{Glob: packageJSON, JSONKeys: jsKeys}, manifestEntry{Glob: goModFile, Line: `^\s*([\w.]+)\s+v`})},
		{name: "a manifest without a glob", settings: manifest(manifestEntry{JSONKeys: keys}), wantErr: []string{"manifest[1].glob: must not be empty"}},
		{name: "a bad glob", settings: manifest(manifestEntry{Glob: "[", JSONKeys: keys}), wantErr: []string{`manifest[1].glob: bad glob "["`}},
		{name: "neither jsonKeys nor line", settings: manifest(manifestEntry{Glob: goModFile}), wantErr: []string{"manifest[1]: set jsonKeys or line"}},
		{name: "both jsonKeys and line", settings: manifest(manifestEntry{Glob: goModFile, JSONKeys: keys, Line: "(a)"}), wantErr: []string{"manifest[1]: set jsonKeys or line, not both"}},
		{name: "a bad line pattern", settings: manifest(manifestEntry{Glob: goModFile, Line: "("}), wantErr: []string{`manifest[1].line: bad pattern "("`}},
		{name: "a line pattern without a group", settings: manifest(manifestEntry{Glob: goModFile, Line: "^require"}), wantErr: []string{"manifest[1].line: pattern", "has no group"}},
		{
			name:     "every problem is reported",
			settings: manifest(manifestEntry{Glob: goModFile}, manifestEntry{Glob: "[", Line: "(a)"}),
			wantErr:  []string{"manifest[1]: set jsonKeys or line", `manifest[2].glob: bad glob "["`},
		},
	}
	for _, tt := range tests {
		rulestest.AssertValidate(t, tt.name, tt.settings.Validate(), tt.wantErr)
	}
}
