package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/initproj"
	"github.com/sviatsviatsviat/wat/internal/setting"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const (
	cmdInit = "init"
)

func testInitCLI() *cli {
	commands := &cli{Init: initCmd{deps: initproj.DefaultDeps()}}
	file := setting.Template{Name: demoModuleName, Header: "a demo"}
	file.Check("one", "first", nil)
	commands.Init.files.Add(file)
	return commands
}

// The files init writes are covered in the initproj package; these tests cover
// what the command layer adds: the path argument, help and the exit-code mapping.
func TestRunInit_writesUnderPathArgument(t *testing.T) {
	dir := t.TempDir()
	outBuf, errBuf := captureStreams(t)

	code := run([]string{cmdInit, dir}, testInitCLI())

	if code != exitOK {
		t.Fatalf("exit = %d, stderr = %q", code, errBuf.String())
	}
	if want := "created .wat/\ncreated .wat/demo.toml\n"; outBuf.String() != want {
		t.Fatalf("stdout = %q, want %q", outBuf.String(), want)
	}
	if errBuf.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", errBuf.String())
	}
	data, err := os.ReadFile(filepath.Join(dir, ".wat", "demo.toml"))
	if err != nil || !strings.Contains(string(data), "[checks.one]\nenabled = true\n") {
		t.Fatalf("demo.toml = %q, err = %v", data, err)
	}
}

func TestRunInit_rerunKeepsFiles(t *testing.T) {
	dir := t.TempDir()
	outBuf, _ := captureStreams(t)

	if code := run([]string{cmdInit, dir}, testInitCLI()); code != exitOK {
		t.Fatalf("first exit = %d", code)
	}
	outBuf.Reset()
	if code := run([]string{cmdInit, dir}, testInitCLI()); code != exitOK {
		t.Fatalf("second exit = %d", code)
	}
	if want := "kept .wat/\nkept .wat/demo.toml\n"; outBuf.String() != want {
		t.Fatalf("stdout = %q, want %q", outBuf.String(), want)
	}
}

func TestRunInit_usageErrors(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantStderr string
	}{
		{name: "too many arguments", args: []string{cmdInit, "a", "b"}, wantStderr: "unexpected argument b"},
		{name: "removed flag", args: []string{cmdInit, "--force"}, wantStderr: "wat: error: unknown flag --force"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, errBuf := captureStreams(t)
			if code := run(tt.args, &cli{}); code != exitUsage {
				t.Fatalf("exit = %d, want %d", code, exitUsage)
			}
			if !strings.Contains(errBuf.String(), tt.wantStderr) {
				t.Fatalf("stderr = %q", errBuf.String())
			}
		})
	}
}

func TestRunInit_pathIsFile(t *testing.T) {
	dir := hooktest.ProjectWithConfigFile(t)
	_, errBuf := captureStreams(t)
	if code := run([]string{cmdInit, dir}, testInitCLI()); code != exitRuntimeFailure {
		t.Fatalf("exit = %d, want %d", code, exitRuntimeFailure)
	}
	if !strings.Contains(errBuf.String(), "wat init:") {
		t.Fatalf("stderr = %q", errBuf.String())
	}
}
