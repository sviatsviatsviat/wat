package initproj

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
)

const content = "{\n  \"gh\": {\n    \"enabled\": true\n  }\n}\n"

func initDir(t *testing.T, dir string) string {
	t.Helper()
	var out bytes.Buffer
	if err := Init(dir, []byte(content), DefaultDeps(), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestInit_createsTheFile(t *testing.T) {
	dir := t.TempDir()
	out := initDir(t, dir)

	got, err := os.ReadFile(filepath.Join(dir, project.FileName))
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
	path := filepath.Join(dir, project.FileName)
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

func TestInit_createsTheDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new", "project")
	if out := initDir(t, dir); out != "created .wat.json\n" {
		t.Fatalf("stdout = %q", out)
	}
	if _, err := os.Stat(filepath.Join(dir, project.FileName)); err != nil {
		t.Fatal(err)
	}
}

func TestInit_errors(t *testing.T) {
	boom := errors.New("boom")

	t.Run("the path is a file", func(t *testing.T) {
		file := regularFile(t)
		if err := Init(file, []byte(content), DefaultDeps(), &bytes.Buffer{}); err == nil {
			t.Fatal("Init of a file path = nil error")
		}
	})

	t.Run("write failure", func(t *testing.T) {
		deps := DefaultDeps()
		deps.WriteFile = func(string, []byte, os.FileMode) error { return boom }
		var out bytes.Buffer
		err := Init(t.TempDir(), []byte(content), deps, &out)
		if !errors.Is(err, boom) || out.Len() != 0 {
			t.Fatalf("err = %v, stdout %q, want the write error and nothing reported", err, out.String())
		}
	})

	t.Run("stat failure", func(t *testing.T) {
		deps := DefaultDeps()
		deps.Stat = func(path string) (os.FileInfo, error) {
			if strings.HasSuffix(path, project.FileName) {
				return nil, boom
			}
			return os.Stat(path)
		}
		if err := Init(t.TempDir(), []byte(content), deps, &bytes.Buffer{}); !errors.Is(err, boom) {
			t.Fatalf("err = %v, want it to wrap the stat error", err)
		}
	})
}

// regularFile returns the path of a file, which is not a directory.
func regularFile(t *testing.T) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "x")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}
