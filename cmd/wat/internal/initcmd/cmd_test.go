package initcmd

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const updatedMessage = "updated .wat.json\n"

const initDefaults = `{
  "demo": {
    "enabled": true
  },
  "other": {
    "enabled": true
  }
}
`

var initTestModules = hooktest.Build(hooktest.Agents(), hooktest.Module{Name: "demo"}, hooktest.Module{Name: "other"})

func writeConfigFile(t *testing.T, dir, content string) string {
	t.Helper()
	path := filepath.Join(dir, ".wat.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func initIn(t *testing.T, dir string, out, errOut io.Writer) int {
	t.Helper()
	t.Chdir(dir)
	project := shared.OpenProject(os.Getwd, initTestModules)
	err := New(depsOf(project, out, errOut)).Run()
	if err == nil {
		return 0
	}
	var code shared.Status
	if !errors.As(err, &code) {
		t.Fatalf("Run = %v, want a shared.Status", err)
	}
	return int(code)
}

func TestRun_writesTheDefaultsInTheWorkingDirectory(t *testing.T) {
	dir := t.TempDir()
	outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}

	code := initIn(t, dir, outBuf, errBuf)

	if code != 0 {
		t.Fatalf("exit = %d, stderr = %q", code, errBuf.String())
	}
	if want := "created .wat.json\n"; outBuf.String() != want {
		t.Fatalf("stdout = %q, want %q", outBuf.String(), want)
	}
	if errBuf.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", errBuf.String())
	}
	data, err := os.ReadFile(filepath.Join(dir, shared.WatFile))
	if err != nil || string(data) != initDefaults {
		t.Fatalf(".wat.json = %q, err = %v, want %q", data, err, initDefaults)
	}
}

func TestRun_rewritesAnExistingFileWithTheEffectiveConfiguration(t *testing.T) {
	dir := t.TempDir()
	path := writeConfigFile(t, dir, `{"demo": {"enabled": false}}`)
	outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}

	code := initIn(t, dir, outBuf, errBuf)

	if code != 0 || errBuf.Len() != 0 {
		t.Fatalf("exit = %d, stderr = %q", code, errBuf.String())
	}
	if want := updatedMessage; outBuf.String() != want {
		t.Fatalf("stdout = %q, want %q", outBuf.String(), want)
	}
	want := strings.Replace(initDefaults, `true`, `false`, 1)
	if data, err := os.ReadFile(path); err != nil || string(data) != want {
		t.Fatalf(".wat.json = %q, err = %v, want %q", data, err, want)
	}

	// Writing the effective configuration again changes nothing.
	outBuf.Reset()
	if code := initIn(t, dir, outBuf, errBuf); code != 0 {
		t.Fatalf("second exit = %d", code)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != want {
		t.Fatalf("second run changed .wat.json: %q, %v", data, err)
	}
}

func TestRun_anInvalidFileIsLeftUntouched(t *testing.T) {
	tests := []struct {
		name       string
		content    string
		wantStderr string
	}{
		{name: "an unknown module", content: `{"nope": {}}`, wantStderr: `no module named "nope"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := writeConfigFile(t, dir, tt.content)
			outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}

			code := initIn(t, dir, outBuf, errBuf)

			if code != shared.ExitRuntimeFailure {
				t.Fatalf("exit = %d, want %d", code, shared.ExitRuntimeFailure)
			}
			if outBuf.Len() != 0 || !strings.Contains(errBuf.String(), "wat init: ") || !strings.Contains(errBuf.String(), tt.wantStderr) {
				t.Fatalf("stdout = %q, stderr = %q, want a wat init diagnostic containing %q", outBuf.String(), errBuf.String(), tt.wantStderr)
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != tt.content {
				t.Fatalf(".wat.json = %q, %v, want it untouched", data, err)
			}
		})
	}
}

func TestRun_aDirectoryNamedLikeTheFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, shared.WatFile), 0o755); err != nil {
		t.Fatal(err)
	}
	outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}
	if code := initIn(t, dir, outBuf, errBuf); code != shared.ExitRuntimeFailure {
		t.Fatalf("exit = %d, want %d", code, shared.ExitRuntimeFailure)
	}
	if !strings.Contains(errBuf.String(), "wat init:") {
		t.Fatalf("stderr = %q", errBuf.String())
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

func depsOf(project shared.Project, stdout, stderr io.Writer) Deps {
	deps := osDeps()
	deps.Project, deps.Stdout, deps.Stderr = project, stdout, stderr
	return deps
}
