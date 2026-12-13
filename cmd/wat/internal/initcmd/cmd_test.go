package initcmd

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
)

const updatedMessage = "updated .wat.json\n"

func TestRun(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name           string
		err            error
		code           shared.Status
		stdout, stderr string
	}{
		{name: "writes the encoded configuration", stdout: "created .wat.json\n"},
		{name: "encode failure", err: boom, code: shared.ExitRuntimeFailure, stderr: "wat init: boom\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			var stdout, stderr bytes.Buffer
			deps := osDeps()
			deps.EncodeConfig = func() ([]byte, error) { return []byte(content), tt.err }
			deps.Stdout, deps.Stderr = &stdout, &stderr

			err := New(deps).Run()

			var code shared.Status
			if err != nil && !errors.As(err, &code) {
				t.Fatalf("Run = %v, want a shared.Status", err)
			}
			if code != tt.code || stdout.String() != tt.stdout || stderr.String() != tt.stderr {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
			}
		})
	}
}

const content = "{\n  \"gh\": {\n    \"enabled\": true\n  }\n}\n"

func initDir(t *testing.T, dir string) string {
	t.Helper()
	t.Chdir(dir)
	var out bytes.Buffer
	if err := writeConfig([]byte(content), osDeps(), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestWriteConfig_createsTheFile(t *testing.T) {
	dir := t.TempDir()
	out := initDir(t, dir)

	got, err := os.ReadFile(filepath.Join(dir, shared.WatFile))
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

func TestWriteConfig_replacesAnExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, shared.WatFile)
	if err := os.WriteFile(path, []byte(`{"gh": {"enabled": false}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	out := initDir(t, dir)

	if got, err := os.ReadFile(path); err != nil || string(got) != content {
		t.Fatalf(".wat.json = %q, %v, want %q", got, err, content)
	}
	if want := updatedMessage; out != want {
		t.Fatalf("stdout = %q, want %q", out, want)
	}
	if again := initDir(t, dir); again != updatedMessage {
		t.Fatalf("second run stdout = %q, want updated again", again)
	}
}

func TestWriteConfig_errors(t *testing.T) {
	boom := errors.New("boom")

	t.Run("write failure", func(t *testing.T) {
		t.Chdir(t.TempDir())
		var out bytes.Buffer
		deps := osDeps()
		deps.WriteFile = func(string, []byte, os.FileMode) error { return boom }
		err := writeConfig([]byte(content), deps, &out)
		if !errors.Is(err, boom) || out.Len() != 0 {
			t.Fatalf("err = %v, stdout %q, want the write error and nothing reported", err, out.String())
		}
	})

	t.Run("stat failure", func(t *testing.T) {
		deps := osDeps()
		deps.Stat = func(string) (os.FileInfo, error) { return nil, boom }
		if err := writeConfig([]byte(content), deps, &bytes.Buffer{}); !errors.Is(err, boom) {
			t.Fatalf("err = %v, want it to wrap the stat error", err)
		}
	})
}

func osDeps() Deps {
	return Deps{Stat: os.Stat, WriteFile: os.WriteFile}
}
