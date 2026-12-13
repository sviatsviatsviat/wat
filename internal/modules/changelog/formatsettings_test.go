package changelog

import "testing"

func TestFormatSettings_Validate(t *testing.T) {
	tests := []struct {
		name   string
		source string
		err    string
	}{
		{name: "none", source: sourceNone},
		{name: "package-json", source: sourcePackageJSON},
		{name: "git-tags", source: sourceGitTags},
		{name: "empty", source: "", err: `versionSource: must be "none", "package-json" or "git-tags", not ""`},
		{name: "unknown", source: "npm", err: `versionSource: must be "none", "package-json" or "git-tags", not "npm"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := formatSettings{VersionSource: tt.source}.Validate()
			switch {
			case tt.err == "" && err != nil:
				t.Fatalf("Validate = %v, want nil", err)
			case tt.err != "" && (err == nil || err.Error() != tt.err):
				t.Fatalf("Validate = %v, want %q", err, tt.err)
			}
		})
	}
}

func TestFormatSettings_Validate_defaults(t *testing.T) {
	s := defaultFormatSettings()
	if want := (formatSettings{Enabled: true, VersionSource: sourceNone}); s != want {
		t.Errorf("defaults = %+v, want %+v", s, want)
	}
	if err := s.Validate(); err != nil {
		t.Errorf("Validate of the defaults = %v, want nil", err)
	}
}
