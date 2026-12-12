package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/paths"
)

const (
	cmdInit = "init"

	initDefaults = `{
  "demo": {
    "enabled": true,
    "one": {
      "enabled": true
    },
    "sized": {
      "enabled": true,
      "kib": 5
    }
  }
}
`
)

func testInitCLI(dir string, out, errOut io.Writer) *cli {
	return fixtureCLI(dir, buildDemo, out, errOut)
}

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
	return run([]string{cmdInit}, testInitCLI(dir, out, errOut), out, errOut)
}

func TestRunInit_writesTheDefaultsInTheWorkingDirectory(t *testing.T) {
	dir := t.TempDir()
	outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}

	code := initIn(t, dir, outBuf, errBuf)

	if code != exitOK {
		t.Fatalf("exit = %d, stderr = %q", code, errBuf.String())
	}
	if want := "created .wat.json\n"; outBuf.String() != want {
		t.Fatalf("stdout = %q, want %q", outBuf.String(), want)
	}
	if errBuf.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", errBuf.String())
	}
	data, err := os.ReadFile(filepath.Join(dir, paths.WatFile))
	if err != nil || string(data) != initDefaults {
		t.Fatalf(".wat.json = %q, err = %v, want %q", data, err, initDefaults)
	}
}

func TestRunInit_rewritesAnExistingFileWithTheEffectiveConfiguration(t *testing.T) {
	dir := t.TempDir()
	path := writeConfigFile(t, dir, `{"demo": {"enabled": false, "sized": {"kib": 9}}}`)
	outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}

	code := initIn(t, dir, outBuf, errBuf)

	if code != exitOK || errBuf.Len() != 0 {
		t.Fatalf("exit = %d, stderr = %q", code, errBuf.String())
	}
	if want := "updated .wat.json\n"; outBuf.String() != want {
		t.Fatalf("stdout = %q, want %q", outBuf.String(), want)
	}
	want := strings.NewReplacer(`"enabled": true,
    "one"`, `"enabled": false,
    "one"`, `"kib": 5`, `"kib": 9`).Replace(initDefaults)
	if data, err := os.ReadFile(path); err != nil || string(data) != want {
		t.Fatalf(".wat.json = %q, err = %v, want %q", data, err, want)
	}

	// Writing the effective configuration again changes nothing.
	outBuf.Reset()
	if code := initIn(t, dir, outBuf, errBuf); code != exitOK {
		t.Fatalf("second exit = %d", code)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != want {
		t.Fatalf("second run changed .wat.json: %q, %v", data, err)
	}
}

func TestRunInit_anInvalidFileIsLeftUntouched(t *testing.T) {
	tests := []struct {
		name       string
		content    string
		wantStderr string
	}{
		{name: "an unknown module", content: unknownModuleFile, wantStderr: unknownModuleProblem},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := writeConfigFile(t, dir, tt.content)
			outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}

			code := initIn(t, dir, outBuf, errBuf)

			if code != exitRuntimeFailure {
				t.Fatalf("exit = %d, want %d", code, exitRuntimeFailure)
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

func TestRunInit_aDirectoryNamedLikeTheFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, paths.WatFile), 0o755); err != nil {
		t.Fatal(err)
	}
	outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}
	if code := initIn(t, dir, outBuf, errBuf); code != exitRuntimeFailure {
		t.Fatalf("exit = %d, want %d", code, exitRuntimeFailure)
	}
	if !strings.Contains(errBuf.String(), "wat init:") {
		t.Fatalf("stderr = %q", errBuf.String())
	}
}
