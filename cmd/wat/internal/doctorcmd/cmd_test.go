package doctorcmd

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const testConfigPath = "project-settings.json"

func reportDeps(t *testing.T, root string, statErr, pathErr error) Deps {
	t.Helper()
	return Deps{
		Root:       root,
		ConfigPath: testConfigPath,
		GetHooks:   func(string) []common.Hook { return nil },
		Stat: func(path string) (os.FileInfo, error) {
			if want := filepath.Join(root, testConfigPath); path != want {
				t.Fatalf("Stat(%q), want %q", path, want)
			}
			return nil, statErr
		},
		LookPath: func(name string) (string, error) {
			if name != "wat" {
				t.Fatalf("LookPath(%q), want wat", name)
			}
			if pathErr != nil {
				return "", pathErr
			}
			return filepath.Join(root, "bin", "wat"), nil
		},
		Getenv:    func(string) string { return "" },
		LookupEnv: func(string) (string, bool) { return "", false },
	}
}

func runDoctor(deps Deps) (string, int, error) {
	var stdout strings.Builder
	var code int
	deps.Stdout = &stdout
	deps.SetResult = func(result int) { code = result }
	err := New(deps).Run()
	return stdout.String(), code, err
}

func TestRun_configAndPath(t *testing.T) {
	root := t.TempDir()
	onPath := fmt.Sprintf("PASS  install    wat on PATH at %s\n", filepath.Join(root, "bin", "wat"))
	const valid = "PASS  config     project-settings.json configuration is valid\n"
	const noProblems = "PASS  install    no install problems\n"
	tests := []struct {
		name    string
		statErr error
		pathErr error
		want    string
	}{
		{
			name:    "missing config uses defaults",
			statErr: os.ErrNotExist,
			want:    fmt.Sprintf("PASS  config     no project-settings.json in %s; the defaults apply\n%s%s", root, onPath, noProblems),
		},
		{
			name: "a report without a failure ends with a passing row",
			want: fmt.Sprint(valid, onPath, noProblems),
		},
		{
			name:    "wat missing from PATH only warns",
			pathErr: os.ErrNotExist,
			want: fmt.Sprint(valid, `WARN  install    wat not found on PATH
      fix: install wat and ensure it is on PATH (or use wat install --wat-path)
`, noProblems),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, code, err := runDoctor(reportDeps(t, root, tt.statErr, tt.pathErr))
			if code != 0 || err != nil || stdout != tt.want {
				t.Fatalf("Run = %d, %v, stdout = %q, want success and %q", code, err, stdout, tt.want)
			}
		})
	}
}

func TestRun_warningsEndWithThePassingRow(t *testing.T) {
	root := t.TempDir()
	deps := reportDeps(t, root, nil, nil)
	deps.GetHooks = func(string) []common.Hook {
		return []common.Hook{{Target: common.Target{Event: "Stop"}}}
	}
	deps.Doctors = []common.Doctor{{Agent: "alpha", Config: common.FlatHookConfig{File: "alpha.json"}.HookConfig()}}
	deps.ReadFile = func(string) ([]byte, error) { return nil, os.ErrNotExist }

	stdout, code, err := runDoctor(deps)

	want := fmt.Sprintf(`PASS  config     project-settings.json configuration is valid
PASS  install    wat on PATH at %s
WARN  alpha      hook config file missing: alpha.json
      fix: run wat install --agent alpha
PASS  install    no install problems
`, filepath.Join(root, "bin", "wat"))
	if code != 0 || err != nil || stdout != want {
		t.Fatalf("Run = %d, %v, stdout = %q, want success and %q", code, err, stdout, want)
	}
}

func TestRun_invalidConfig(t *testing.T) {
	deps := Deps{
		Root:       t.TempDir(),
		ConfigPath: testConfigPath,
		LoadErr:    errors.New(`project-settings.json: no module named "nosuch"`),
		Doctors:    []common.Doctor{{Config: common.FlatHookConfig{File: "alpha.json"}.HookConfig()}},
		Getenv:     func(string) string { return "" },
		LookupEnv:  func(string) (string, bool) { return "", false },
	}

	stdout, code, err := runDoctor(deps)

	const want = `FAIL  config     project-settings.json: no module named "nosuch"
      fix: fix the problems named above in project-settings.json and re-run wat doctor
FAIL  install    cannot verify install without a valid project-settings.json
      fix: fix project-settings.json and re-run wat doctor

wat doctor: 2 check(s) failed
`
	if code != 4 || err != nil || stdout != want {
		t.Fatalf("Run = %d, %v, stdout = %q, want exit 4 and %q", code, err, stdout, want)
	}
}

func TestRun_noWorkingDirectory(t *testing.T) {
	boom := errors.New("getwd: boom")
	stdout, code, err := runDoctor(Deps{LoadErr: boom})
	if code != 0 || !errors.Is(err, boom) || stdout != "" {
		t.Fatalf("Run = %d, %v, stdout = %q, want only the getwd error", code, err, stdout)
	}
}

func TestRun_reportsEveryDoctorInOrder(t *testing.T) {
	root := t.TempDir()
	doctor := func(agent string, diagnosis common.Diagnosis) common.Doctor {
		return common.Doctor{
			Agent:    agent,
			Config:   common.FlatHookConfig{File: fmt.Sprintf("%s.json", agent)}.HookConfig(),
			Settings: func(hooks.JSONObject) []common.Diagnosis { return []common.Diagnosis{diagnosis} },
		}
	}
	deps := reportDeps(t, root, nil, nil)
	deps.GetHooks = func(agent string) []common.Hook {
		if agent != "beta" {
			return nil
		}
		return []common.Hook{{Target: common.Target{Agent: "beta", Event: "Stop"}}}
	}
	deps.Doctors = []common.Doctor{
		doctor("beta", common.Diagnosis{Level: common.Fail, Message: "broken entry", Fix: "repair the entry"}),
		doctor("alpha", common.Diagnosis{Level: common.Warn, Message: "hooks are off"}),
	}
	var reads []string
	deps.ReadFile = func(path string) ([]byte, error) {
		reads = append(reads, path)
		return []byte("{}"), nil
	}

	stdout, code, err := runDoctor(deps)

	if want := []string{filepath.Join(root, "beta.json"), filepath.Join(root, "alpha.json")}; !slices.Equal(reads, want) {
		t.Errorf("ReadFile calls = %q, want %q", reads, want)
	}
	want := fmt.Sprintf(`PASS  config     project-settings.json configuration is valid
PASS  install    wat on PATH at %s
WARN  beta       missing hook entry for Stop
      fix: run wat install --agent beta
FAIL  beta       broken entry
      fix: repair the entry
WARN  alpha      hooks are off

wat doctor: 1 check(s) failed
`, filepath.Join(root, "bin", "wat"))
	if code != 4 || err != nil || stdout != want {
		t.Fatalf("Run = %d, %v, stdout = %q, want exit 4 and %q", code, err, stdout, want)
	}
}

const sampleSubject = "demo"

func TestPrintResult_knownStatuses(t *testing.T) {
	var buf bytes.Buffer
	printResult(&buf, common.Diagnosis{Subject: sampleSubject, Level: common.Pass, Message: "ok"}, false)
	if got := buf.String(); !strings.HasPrefix(got, "PASS") {
		t.Fatalf("pass prefix = %q", got)
	}
	buf.Reset()
	printResult(&buf, common.Diagnosis{Subject: sampleSubject, Level: common.Fail, Message: "bad", Fix: "fix it"}, false)
	if got := buf.String(); !strings.Contains(got, "FAIL") || !strings.Contains(got, "fix: fix it") {
		t.Fatalf("fail output = %q", got)
	}
	buf.Reset()
	printResult(&buf, common.Diagnosis{Subject: sampleSubject, Level: common.Warn, Message: "maybe"}, false)
	if got := buf.String(); !strings.HasPrefix(got, "WARN") {
		t.Fatalf("warn prefix = %q", got)
	}
}

func TestPrintResult_unknownStatus(t *testing.T) {
	var buf bytes.Buffer
	printResult(&buf, common.Diagnosis{Subject: sampleSubject, Level: common.Level(99), Message: "odd"}, false)
	if got := buf.String(); !strings.HasPrefix(got, "????") {
		t.Fatalf("unknown prefix = %q", got)
	}
}

func TestPrintResult_color(t *testing.T) {
	var buf bytes.Buffer
	printResult(&buf, common.Diagnosis{Subject: sampleSubject, Level: common.Pass, Message: "ok"}, true)
	got := buf.String()
	if !strings.Contains(got, ansiGreen) || !strings.Contains(got, ansiReset) {
		t.Fatalf("expected green PASS, got %q", got)
	}
	buf.Reset()
	printResult(&buf, common.Diagnosis{Subject: "install", Level: common.Warn, Message: "gap"}, true)
	got = buf.String()
	if !strings.Contains(got, ansiYellow) {
		t.Fatalf("expected yellow WARN, got %q", got)
	}
	buf.Reset()
	printResult(&buf, common.Diagnosis{Subject: "script", Level: common.Fail, Message: "bad"}, true)
	got = buf.String()
	if !strings.Contains(got, ansiRed) {
		t.Fatalf("expected red FAIL, got %q", got)
	}
}

func TestColorEnabled(t *testing.T) {
	t.Run("no_color", func(t *testing.T) {
		deps := Deps{
			LookupEnv: func(key string) (string, bool) {
				if key == "NO_COLOR" {
					return "1", true
				}
				return "", false
			},
			Getenv:     func(string) string { return "1" },
			IsTerminal: func(io.Writer) bool { return true },
		}
		if colorEnabled(deps, io.Discard) {
			t.Fatal("NO_COLOR should disable color")
		}
	})
	t.Run("force_color", func(t *testing.T) {
		deps := Deps{
			LookupEnv: func(string) (string, bool) { return "", false },
			Getenv: func(key string) string {
				if key == "FORCE_COLOR" {
					return "1"
				}
				return ""
			},
			IsTerminal: func(io.Writer) bool { return false },
		}
		if !colorEnabled(deps, io.Discard) {
			t.Fatal("FORCE_COLOR should enable color")
		}
	})
	t.Run("terminal", func(t *testing.T) {
		deps := Deps{
			LookupEnv:  func(string) (string, bool) { return "", false },
			Getenv:     func(string) string { return "" },
			IsTerminal: func(io.Writer) bool { return true },
		}
		if !colorEnabled(deps, io.Discard) {
			t.Fatal("terminal should enable color")
		}
	})
}

func TestPrintFailureSummary(t *testing.T) {
	var buf bytes.Buffer
	printFailureSummary(&buf, 0, false)
	if buf.Len() != 0 {
		t.Fatalf("expected empty summary for 0 fails, got %q", buf.String())
	}
	printFailureSummary(&buf, 2, false)
	if got := buf.String(); got != "\nwat doctor: 2 check(s) failed\n" {
		t.Fatalf("summary = %q", got)
	}

	buf.Reset()
	printFailureSummary(&buf, 2, true)
	got := buf.String()
	want := "\n" + ansiRed + "wat doctor: 2 check(s) failed" + ansiReset + "\n"
	if got != want {
		t.Fatalf("colored summary = %q, want %q", got, want)
	}
}
