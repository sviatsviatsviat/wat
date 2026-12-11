package decisions

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/settings/settingstest"
)

const (
	outside = "inside the repository"
	notSub  = "subdirectory"
)

func TestRecordsSettings_Validate(t *testing.T) {
	for dir, want := range map[string]string{
		"docs/decisions":   "",
		"docs/decisions/":  "",
		"adr":              "",
		"a/../b":           "",
		"..a/b":            "",
		"":                 "must not be empty",
		"/abs/decisions":   "relative to the repository root",
		"..":               outside,
		"../outside":       outside,
		"docs/../../x":     outside,
		".":                notSub,
		"docs/..":          notSub,
		"./":               notSub,
		"docs/decisions/.": "",
	} {
		_, err := settingstest.Read("decisions.records", defaultRecordsSettings(), fmt.Sprintf(`{"dir": %q}`, dir))
		switch {
		case want == "" && err != nil:
			t.Errorf("dir %q: Read = %v, want nil", dir, err)
		case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
			t.Errorf("dir %q: Read = %v, want it to contain %q", dir, err, want)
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
	if s, err := settingstest.Read("decisions.records", defaultRecordsSettings(), ""); err != nil || s.Dir != defaultDir {
		t.Errorf("Read of no table = %+v, %v, want the default dir", s, err)
	}
}
