package decisions

import "testing"

func TestRecordsSettings_Validate(t *testing.T) {
	for dir, want := range map[string]string{
		"docs/decisions": "",
		"/abs/decisions": "dir: must be relative to the repository root",
	} {
		got := ""
		if err := (recordsSettings{Dir: dir}).Validate(); err != nil {
			got = err.Error()
		}
		if got != want {
			t.Errorf("dir %q: Validate = %q, want %q", dir, got, want)
		}
	}
}

func TestRecordsSettings_dir(t *testing.T) {
	for dir, want := range map[string]string{"docs/decisions/": "docs/decisions", "./adr": "adr", "a//b": "a/b"} {
		if got := (recordsSettings{Dir: dir}).dir(); got != want {
			t.Errorf("dir() of %q = %q, want %q", dir, got, want)
		}
	}
}

func TestRecordsSettings_Validate_defaults(t *testing.T) {
	s := defaultRecordsSettings()
	if err := s.Validate(); err != nil || s.Dir != defaultDir {
		t.Errorf("defaults = %+v, Validate = %v, want the default dir", s, err)
	}
}
