package e2e_test

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

var (
	watBinaryOnce sync.Once
	watBinaryPath string
	watBinaryDir  string
	watBinaryErr  error
)

const gitHubActions = "GITHUB_ACTIONS"

func TestMain(m *testing.M) {
	// The tests also run in GitHub Actions, where wat check prints more.
	_ = os.Unsetenv(gitHubActions)
	code := m.Run()
	if watBinaryDir != "" {
		_ = os.RemoveAll(watBinaryDir)
	}
	os.Exit(code)
}

func buildWat(t *testing.T) string {
	t.Helper()

	root := moduleRoot(t)
	watBinaryOnce.Do(func() {
		dir, err := os.MkdirTemp("", "wat-e2e-bin-*")
		if err != nil {
			watBinaryErr = err
			return
		}
		watBinaryDir = dir
		var name strings.Builder
		name.WriteString("wat")
		if runtime.GOOS == "windows" {
			name.WriteString(".exe")
		}
		watBinaryPath = filepath.Join(dir, name.String())
		cmd := exec.Command("go", "build", "-buildvcs=true",
			"-o", watBinaryPath, "./cmd/wat")
		cmd.Dir = root
		var out []byte
		out, watBinaryErr = cmd.CombinedOutput()
		if watBinaryErr != nil {
			watBinaryErr = &buildError{err: watBinaryErr, out: out}
		}
	})
	if watBinaryErr != nil {
		t.Fatalf("go build ./cmd/wat: %v", watBinaryErr)
	}
	return watBinaryPath
}

func writeProject(t *testing.T, config string) string {
	t.Helper()
	root := t.TempDir()
	writeTree(t, root, map[string]string{watConfigFile: config})
	return root
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("go", "env", "GOMOD").Output()
	if err != nil {
		t.Fatalf("go env GOMOD: %v", err)
	}
	mod := strings.TrimSpace(string(out))
	// go env GOMOD reports /dev/null on Unix and NUL on Windows when outside a module.
	if mod == "" || mod == "/dev/null" || strings.EqualFold(mod, "NUL") {
		t.Fatal("not inside a Go module")
	}
	return filepath.Dir(mod)
}

func runWat(t *testing.T, binary, dir string, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()
	return runWatWithStdin(t, binary, dir, nil, args...)
}

func runWatWithStdin(t *testing.T, binary, dir string, stdin io.Reader, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()

	cmd := exec.Command(binary, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("PATH=%s%s%s", filepath.Dir(binary), string(os.PathListSeparator), os.Getenv("PATH")),
	)
	cmd.Stdin = stdin

	var outBuf, errBuf strings.Builder
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	exitCode = 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			t.Fatalf("run wat %v: %v\nstdout:\n%s\nstderr:\n%s", args, err, outBuf.String(), errBuf.String())
		}
	}
	return outBuf.String(), errBuf.String(), exitCode
}
