package e2e_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	moduleFiles        = "files"
	moduleDecisions    = "decisions"
	moduleExemptions   = "exemptions"
	moduleDependencies = "dependencies"
	checkCommitMessage = "commits.message"
)

var moduleNames = []string{"agentContext", "docs", moduleFiles, moduleDecisions, "changelog", "ciPins", "commits", moduleExemptions, moduleDependencies}

func moduleProject(t *testing.T, modules map[string]string) string {
	t.Helper()
	return writeProject(t, watConfig(t, modules))
}

func watConfig(t *testing.T, modules map[string]string) string {
	t.Helper()
	var config strings.Builder
	config.WriteString("{\n")
	listed := 0
	for i, name := range moduleNames {
		if i > 0 {
			config.WriteString(",\n")
		}
		body, ok := modules[name]
		if ok {
			listed++
		} else {
			body = `{"enabled": false}`
		}
		fmt.Fprintf(&config, "%q:%s", name, body)
	}
	config.WriteString("\n}\n")
	if listed != len(modules) {
		t.Fatalf("modules %v name a module that does not exist", modules)
	}
	return config.String()
}

func TestWatCheck_emptyProject(t *testing.T) {
	binary := buildWat(t)
	dir := moduleProject(t, nil)

	stdout, stderr, code := runWat(t, binary, dir, "check")
	if code != 0 {
		t.Fatalf("exit = %d, want 0\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if stdout != "" || stderr != "" {
		t.Fatalf("stdout = %q, stderr = %q, want both empty", stdout, stderr)
	}
}

func TestWatCheck_unknownModuleConfig(t *testing.T) {
	binary := buildWat(t)
	dir := writeProject(t, `{"nosuchmodule": {"x": {"enabled": true}}}`)

	stdout, stderr, code := runWat(t, binary, dir, "check")
	if code != 1 {
		t.Fatalf("exit = %d, want 1\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, `no module named "nosuchmodule"`) {
		t.Fatalf("stderr = %q, want the unknown module", stderr)
	}
}

func TestWatCheck_invalidSettings(t *testing.T) {
	binary := buildWat(t)
	dir := writeProject(t, `{
  "changelog": {"format": {"versionSource": "npm"}},
  "decisions": {"hooks": {"base": ""}},
  "dependencies": {"hooks": {"commands": ["("]}},
  "exemptions": {"hooks": {"base": ""}},
  "files": {"size": {"maxKib": 0}}
}`)

	stdout, stderr, code := runWat(t, binary, dir, "check")
	if code != 1 || stdout != "" {
		t.Fatalf("exit = %d, stdout = %q, want 1 and empty\nstderr:\n%s", code, stdout, stderr)
	}
	for _, want := range []string{
		"changelog.format.versionSource: must be",
		"decisions.hooks.base: must not be empty",
		`dependencies.hooks.commands: bad pattern "("`,
		"exemptions.hooks.base: must not be empty",
		"files.size.maxKib: must be at least 1",
	} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr = %q, want it to contain %q", stderr, want)
		}
	}
}

func TestWatCheck_unknownArgument(t *testing.T) {
	binary := buildWat(t)
	dir := moduleProject(t, nil)

	stdout, stderr, code := runWat(t, binary, dir, "check", "nosuchmodule")
	if code != 1 {
		t.Fatalf("exit = %d, want 1\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if stdout != "" || !strings.Contains(stderr, `no enabled check matches "nosuchmodule"`) {
		t.Fatalf("stdout = %q, stderr = %q", stdout, stderr)
	}
}

func TestWatCheck_withoutConfigFile(t *testing.T) {
	binary := buildWat(t)
	dir := t.TempDir()
	gitRepo(t, dir, "init", "--quiet")

	stdout, stderr, code := runWat(t, binary, dir, "check")
	if code != 1 {
		t.Fatalf("exit = %d, want 1\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "agentContext.agentsImport: ") {
		t.Fatalf("stdout = %q, want the findings of the default checks", stdout)
	}
}

func gitRepo(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func writeTree(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWatCheck_filesSizeOptions(t *testing.T) {
	binary := buildWat(t)
	dir := moduleProject(t, map[string]string{
		moduleFiles: `{"size": {"maxKib": 2, "exempt": ["pnpm-lock.yaml", "testdata/**"]}}`,
	})
	writeTree(t, dir, map[string]string{
		"big.bin":            strings.Repeat("x", 3*1024),
		"sub/pnpm-lock.yaml": strings.Repeat("x", 3*1024),
		"testdata/a/b.bin":   strings.Repeat("x", 3*1024),
		"small.bin":          "x",
	})
	gitRepo(t, dir, "init", "--quiet")
	gitRepo(t, dir, "add", ".")

	stdout, stderr, code := runWat(t, binary, dir, "check")
	if code != 1 {
		t.Fatalf("exit = %d, want 1\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if want := "files.size: big.bin: 3 KiB is over the 2 KiB limit\n"; stdout != want || stderr != "" {
		t.Fatalf("stdout = %q, stderr = %q, want stdout %q", stdout, stderr, want)
	}
}

func TestWatCheck_docsAndFilesModules(t *testing.T) {
	binary := buildWat(t)
	dir := moduleProject(t, map[string]string{
		"docs":      "{}",
		moduleFiles: "{}",
	})
	files := map[string]string{
		"README.md":        "See [the guide](docs/guide.md) and [the plan](docs/plan.md).\n",
		"docs/guide.md":    "Back to [the readme](../README.md).\n",
		"fixture.bin":      strings.Repeat("x", 512*1024+1),
		"ignored/notes.md": "[gone](gone.md)\n",
		".gitignore":       "ignored/\n",
		"untracked-new.md": "[gone](gone.md)\n",
	}
	writeTree(t, dir, files)
	gitRepo(t, dir, "init", "--quiet")
	gitRepo(t, dir, "add", "README.md", "docs", "fixture.bin", ".gitignore")

	stdout, stderr, code := runWat(t, binary, dir, "check")
	if code != 1 {
		t.Fatalf("exit = %d, want 1\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	want := `docs.links: README.md:1: broken link docs/plan.md
docs.links: untracked-new.md:1: broken link gone.md
files.size: fixture.bin: 513 KiB is over the 512 KiB limit
`
	if stdout != want || stderr != "" {
		t.Fatalf("stdout = %q, stderr = %q, want stdout %q", stdout, stderr, want)
	}
}

func TestWatCheck_changelogFormatOptions(t *testing.T) {
	dir := moduleProject(t, map[string]string{
		"changelog": `{"format": {"vPrefix": true}}`,
	})
	writeTree(t, dir, map[string]string{
		"CHANGELOG.md": "# Changelog\n\n## [Unreleased]\n\n## [v1.0.0] - 2026-01-02\n\n## [0.9.0] - 2026-01-01\n\n### Added\n\n- A thing.\n",
	})
	gitRepo(t, dir, "init", "--quiet")
	gitRepo(t, dir, "add", ".")

	wantFindings(t, dir, `changelog.format: CHANGELOG.md:5: release 1.0.0 has no entries
changelog.format: CHANGELOG.md:7: "## [0.9.0] - 2026-01-01" must be "## [vX.Y.Z] - YYYY-MM-DD"
`)
}

func wantFindings(t *testing.T, dir, want string) {
	t.Helper()
	stdout, stderr, code := runWat(t, buildWat(t), dir, "check")
	if code != 1 {
		t.Fatalf("exit = %d, want 1\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if stdout != want || stderr != "" {
		t.Fatalf("stdout = %q, stderr = %q, want stdout %q", stdout, stderr, want)
	}
}

func TestWatCheck_agentContextDecisionsAndCIPinsModules(t *testing.T) {
	binary := buildWat(t)
	dir := moduleProject(t, map[string]string{
		"agentContext":  "{}",
		moduleDecisions: "{}",
		"ciPins":        "{}",
	})
	record := strings.Join([]string{
		"# Use files", "", "## Context and Problem Statement", "", "Where?", "",
		"## Considered Options", "", "- Files", "- Database", "",
		"## Decision Outcome", "", `Chosen option: "Files", because it is simple.`, "", "",
	}, "\n")
	argued := strings.Join([]string{
		"## Pros and Cons of the Options", "", "### Files", "", "- Good, because it is simple", "- Bad, because it is slow", "",
		"### Database", "", "- Good, because it is fast", "- Bad, because it is heavy", "",
	}, "\n")
	writeTree(t, dir, map[string]string{
		"CLAUDE.md":                      "# Notes\n",
		".agents/skills/adr/SKILL.md":    "---\nname: other\ndescription: Records a decision.\n---\n",
		"docs/decisions/0001-first.md":   record + argued,
		"docs/decisions/0003-third.md":   record,
		".github/workflows/ci.yml":       "jobs:\n  build:\n    steps:\n      - uses: actions/checkout@v4\n      - uses: actions/setup-go@v5.0.0\n      - uses: ./local\n",
		".github/workflows/release.yaml": "steps:\n  - uses: a/b@main\n",
	})
	gitRepo(t, dir, "init", "--quiet")
	gitRepo(t, dir, "add", ".")

	wantLines := []string{
		"agentContext.agentsImport: CLAUDE.md: must import @AGENTS.md",
		`agentContext.skills: .agents/skills/adr/SKILL.md: name "other" must equal directory "adr"`,
		"decisions.records: docs/decisions: number 0002 is missing",
		`decisions.records: docs/decisions/0003-third.md: missing "## Pros and Cons of the Options"`,
		"ciPins.actions: .github/workflows/ci.yml:4: actions/checkout@v4 must pin an exact @vN.N.N tag",
		"ciPins.actions: .github/workflows/release.yaml:2: a/b@main must pin an exact @vN.N.N tag",
	}
	stdout, stderr, code := runWat(t, binary, dir, "check")
	gotLines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	if code != 1 || stderr != "" || !slices.Equal(gotLines, wantLines) {
		t.Fatalf("exit = %d, want 1\nstdout:\n%s\nstderr:\n%s\nwant stdout lines:\n%s", code, stdout, stderr, strings.Join(wantLines, "\n"))
	}
}

func TestWatCheck_commitMessage(t *testing.T) {
	binary := buildWat(t)
	dir := moduleProject(t, map[string]string{
		"commits": `{"message": {"scopes": ["hook", "ci"]}}`,
	})
	writeTree(t, dir, map[string]string{
		"good.txt": "# comment\n\nfeat(hook): add a rule\n",
		"bad.txt":  "feat(web): add a page.\n",
	})

	tests := []struct {
		name                   string
		args                   []string
		wantCode               int
		wantStdout, wantStderr string
	}{
		{name: "left out without the flag", args: []string{cmdCheck}},
		{name: "named without the flag", args: []string{cmdCheck, checkCommitMessage}, wantCode: 1, wantStderr: "wat check: commits.message needs --commit-message\n"},
		{name: "valid message", args: []string{cmdCheck, checkCommitMessage, "--commit-message", "good.txt"}},
		{
			name:       "invalid message",
			args:       []string{cmdCheck, checkCommitMessage, "--commit-message", "bad.txt"},
			wantCode:   1,
			wantStdout: "commits.message: scope must be \"hook\" or \"ci\", not \"web\"\ncommits.message: subject must not end with a period\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, code := runWat(t, binary, dir, tt.args...)
			if code != tt.wantCode || stdout != tt.wantStdout || stderr != tt.wantStderr {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q, want %d, %q and %q", code, stdout, stderr, tt.wantCode, tt.wantStdout, tt.wantStderr)
			}
		})
	}
}
