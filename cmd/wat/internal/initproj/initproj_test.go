package initproj

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
)

const content = "{\n  \"gh\": {\n    \"enabled\": true\n  }\n}\n"

func initDir(t *testing.T, dir string) string {
	t.Helper()
	t.Chdir(dir)
	var out bytes.Buffer
	if err := Init([]byte(content), DefaultDeps(), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestInit_createsTheFile(t *testing.T) {
	dir := t.TempDir()
	out := initDir(t, dir)

	got, err := os.ReadFile(filepath.Join(dir, config.FileName))
	if err != nil || string(got) != content {
		t.Fatalf(".wat.json = %q, %v, want %q", got, err, content)
	}
	if want := "created .wat.json\n"; out != want {
		t.Fatalf("stdout = %q, want %q", out, want)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("directory holds %v, %v, want only .wat.json", entries, err)
	}
}

func TestInit_replacesAnExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, config.FileName)
	if err := os.WriteFile(path, []byte(`{"gh": {"enabled": false}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	out := initDir(t, dir)

	if got, err := os.ReadFile(path); err != nil || string(got) != content {
		t.Fatalf(".wat.json = %q, %v, want %q", got, err, content)
	}
	if want := "updated .wat.json\n"; out != want {
		t.Fatalf("stdout = %q, want %q", out, want)
	}
	if again := initDir(t, dir); again != "updated .wat.json\n" {
		t.Fatalf("second run stdout = %q, want updated again", again)
	}
}

func TestInit_errors(t *testing.T) {
	boom := errors.New("boom")

	t.Run("write failure", func(t *testing.T) {
		t.Chdir(t.TempDir())
		deps := DefaultDeps()
		deps.WriteFile = func(string, []byte, os.FileMode) error { return boom }
		var out bytes.Buffer
		err := Init([]byte(content), deps, &out)
		if !errors.Is(err, boom) || out.Len() != 0 {
			t.Fatalf("err = %v, stdout %q, want the write error and nothing reported", err, out.String())
		}
	})

	t.Run("stat failure", func(t *testing.T) {
		deps := DefaultDeps()
		deps.Stat = func(string) (os.FileInfo, error) { return nil, boom }
		if err := Init([]byte(content), deps, &bytes.Buffer{}); !errors.Is(err, boom) {
			t.Fatalf("err = %v, want it to wrap the stat error", err)
		}
	})
}
