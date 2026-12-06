package dependencies

import (
	"strings"
	"testing"
)

func TestNewSettings_defaultsAreEmptyAndValid(t *testing.T) {
	defaults := NewSettings().(*settings)
	if err := defaults.Validate(); err != nil {
		t.Fatalf("Validate on the defaults: %v", err)
	}
	if defaults.Cite != "" || len(defaults.Commands) != 0 || len(defaults.Manifest) != 0 {
		t.Errorf("defaults = %+v, want everything empty", defaults)
	}
	if NewSettings().(*settings) == defaults {
		t.Error("NewSettings returned a shared value")
	}
}

func TestSettings_Validate(t *testing.T) {
	manifests := func(m ...manifestEntry) *settings { return &settings{Manifest: m} }
	tests := []struct {
		name    string
		s       *settings
		wantErr []string
	}{
		{name: "the examples", s: manifests(manifestEntry{Glob: packageJSON, JSONKeys: jsKeys}, manifestEntry{Glob: goModFile, Line: goModLine})},
		{name: "a lookahead is not RE2", s: &settings{Commands: []string{`a(?!b)`}}, wantErr: []string{`commands: bad pattern "a(?!b)"`}},
		{name: "a manifest without a glob", s: manifests(manifestEntry{JSONKeys: jsKeys}), wantErr: []string{"manifest[1]: glob must not be empty"}},
		{name: "a bad glob", s: manifests(manifestEntry{Glob: "[", JSONKeys: jsKeys}), wantErr: []string{`manifest[1]: bad glob "["`}},
		{name: "neither json-keys nor line", s: manifests(manifestEntry{Glob: goModFile}), wantErr: []string{"manifest[1]: set json-keys or line"}},
		{name: "both json-keys and line", s: manifests(manifestEntry{Glob: goModFile, JSONKeys: jsKeys, Line: goModLine}), wantErr: []string{"manifest[1]: set json-keys or line, not both"}},
		{name: "a bad line pattern", s: manifests(manifestEntry{Glob: goModFile, Line: "("}), wantErr: []string{`manifest[1] line: bad pattern "("`}},
		{name: "a line pattern without a group", s: manifests(manifestEntry{Glob: goModFile, Line: `^require`}), wantErr: []string{"manifest[1] line: pattern", "has no group"}},
		{
			name:    "every problem is reported",
			s:       &settings{Commands: []string{"("}, Manifest: []manifestEntry{{Glob: goModFile}, {Glob: "[", Line: `(a)`}}},
			wantErr: []string{"commands: bad pattern", "manifest[1]: set json-keys or line", `manifest[2]: bad glob "["`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := ""
			if err := tt.s.Validate(); err != nil {
				msg = err.Error()
			}
			if (msg == "") != (len(tt.wantErr) == 0) {
				t.Fatalf("Validate = %q, want %q", msg, tt.wantErr)
			}
			for _, want := range tt.wantErr {
				if !strings.Contains(msg, want) {
					t.Errorf("Validate = %q, want it to contain %q", msg, want)
				}
			}
		})
	}
}
