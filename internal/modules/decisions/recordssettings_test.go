package decisions

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/setting"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

const (
	outside = "inside the repository"
	notSub  = "subdirectory"
	keyDir  = "dir"
)

func TestRecordsSettings_Read(t *testing.T) {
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
		err := settingtest.Read(&recordsSettings{}, "checks.records", setting.Table{keyDir: dir})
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
		if got := (&recordsSettings{Dir: dir}).dir(); got != want {
			t.Errorf("dir() of %q = %q, want %q", dir, got, want)
		}
	}
}

func TestRecordsSettings_Read_defaultsAndTypos(t *testing.T) {
	var s recordsSettings
	if err := settingtest.Read(&s, "checks.records", nil); err != nil || s.Dir != defaultDir {
		t.Errorf("Read of no table = %+v, %v, want the default dir", s, err)
	}
	if err := settingtest.Read(&s, "checks.records", setting.Table{keyDir: defaultDir, "directory": "x"}); err == nil || err.Error() != "unknown key checks.records.directory" {
		t.Errorf("Read of a typo = %v, want an unknown key", err)
	}
}
