package e2e_test

import (
	"os"
	"strings"
	"testing"
)

const (
	jsGuard       = `{"exemptions": {"cite": "(AGENTS.md \"Exemptions\")", "code": ["*.ts"], "inline": ["(//|/\\*)\\s*eslint-disable"], "protectedFiles": [".gitignore"]}}`
	eslintLine    = "run();\n// eslint-disable-next-line\nrun();\n"
	filesSizeOn   = "{\n\"size\": {\n\"enabled\": true\n}\n}"
	watConfigFile = ".wat.json"
	srcA          = "src/a.ts"
	srcB          = "src/b.ts"
	flagBase      = "--base"
	eslintWarning = `guard.exemptions: warning: src/b.ts:2: adds the inline exemption "// eslint-disable", which may hide a problem that the change caused (AGENTS.md "Exemptions")`
)

func guardRepo(t *testing.T) string {
	t.Helper()
	return branchRepo(t, map[string]string{moduleGuard: jsGuard, moduleFiles: filesSizeOn}, map[string]string{srcA: "run();\n"})
}

func branchRepo(t *testing.T, modules, files map[string]string) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir := moduleProject(t, modules)
	writeTree(t, dir, files)
	gitRepo(t, dir, "init", "--quiet", "-b", "main")
	commitAll(t, dir)
	gitRepo(t, dir, "switch", "--quiet", "-c", "work")
	return dir
}

func commitAll(t *testing.T, dir string) {
	t.Helper()
	gitRepo(t, dir, "add", ".")
	gitRepo(t, dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "--quiet", "-m", "change")
}

func checkOutput(t *testing.T, binary, dir string, args ...string) string {
	t.Helper()
	stdout, stderr, code := runWat(t, binary, dir, append([]string{cmdCheck}, args...)...)
	if code != 0 || stderr != "" {
		t.Fatalf("exit = %d, stderr = %q, want 0 and empty\nstdout:\n%s", code, stderr, stdout)
	}
	return stdout
}

func TestWatCheck_guardWarnsOfCommittedAndUncommittedExemptions(t *testing.T) {
	binary := buildWat(t)
	dir := guardRepo(t)
	if got := checkOutput(t, binary, dir); got != "" {
		t.Fatalf("stdout of a branch without changes = %q, want empty", got)
	}
	writeTree(t, dir, map[string]string{srcB: eslintLine})
	commitAll(t, dir)
	writeTree(t, dir, map[string]string{srcA: "other();\n", ".gitignore": "bin\n"})

	want := strings.Join([]string{
		`guard.exemptions: warning: .gitignore: the branch added a protected file, which may weaken what the file controls (AGENTS.md "Exemptions")`,
		eslintWarning,
		"",
	}, "\n")
	if got := checkOutput(t, binary, dir); got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestWatCheck_theBranchCannotSwitchItsWarningsOff(t *testing.T) {
	binary := buildWat(t)
	dir := guardRepo(t)
	writeTree(t, dir, map[string]string{srcB: eslintLine, watConfigFile: watConfig(t, nil)})

	got := checkOutput(t, binary, dir)

	if !strings.Contains(got, eslintWarning) || !strings.Contains(got, "guard.exemptions: warning: .wat.json:") {
		t.Fatalf("stdout = %q, want the warnings of the rules on main", got)
	}
}

func TestWatCheck_anInvalidConfigOfTheBaseLeavesTheRulesOfTheBranch(t *testing.T) {
	binary := buildWat(t)
	dir := guardRepo(t)
	valid := watConfig(t, map[string]string{moduleGuard: jsGuard})
	gitRepo(t, dir, "switch", "--quiet", "main")
	writeTree(t, dir, map[string]string{watConfigFile: `{"guard": {"hooks": {}}}`})
	commitAll(t, dir)
	gitRepo(t, dir, "switch", "--quiet", "-c", "migrate")
	writeTree(t, dir, map[string]string{watConfigFile: valid, srcB: eslintLine})

	got := checkOutput(t, binary, dir)

	if !strings.HasPrefix(got, "wat check: warning: .wat.json: the branch is judged by its own rules, ") || !strings.Contains(got, eslintWarning) {
		t.Fatalf("stdout = %q, want a warning of the invalid base and the warnings of the branch's rules", got)
	}
}

func TestWatCheck_baseOfTheBranch(t *testing.T) {
	binary := buildWat(t)
	dir := guardRepo(t)
	writeTree(t, dir, map[string]string{srcB: eslintLine})
	gitRepo(t, dir, "branch", "-m", "main", "trunk")

	stdout, stderr, code := runWat(t, binary, dir, cmdCheck)
	for _, want := range []string{"guard.exemptions: could not check: ", "main", "--base <ref>", `"base" in .wat.json`} {
		if code != 1 || stdout != "" || !strings.Contains(stderr, want) {
			t.Fatalf("exit = %d, stdout = %q, stderr = %q, want 1 and %q on stderr", code, stdout, stderr, want)
		}
	}

	if got := checkOutput(t, binary, dir, flagBase, "trunk"); !strings.Contains(got, eslintWarning) {
		t.Fatalf("stdout with --base = %q, want %q", got, eslintWarning)
	}
	config := strings.Replace(watConfig(t, map[string]string{moduleGuard: jsGuard}), "{", `{"base": "trunk",`, 1)
	writeTree(t, dir, map[string]string{watConfigFile: config})
	if got := checkOutput(t, binary, dir); !strings.Contains(got, eslintWarning) {
		t.Fatalf("stdout with the base setting = %q, want %q", got, eslintWarning)
	}
}

func TestWatCheck_annotatesWarningsInGitHubActions(t *testing.T) {
	binary := buildWat(t)
	dir := guardRepo(t)
	writeTree(t, dir, map[string]string{srcB: eslintLine})
	t.Setenv(gitHubActions, "true")

	want := strings.Join([]string{
		eslintWarning,
		`::warning file=src/b.ts,line=2,title=guard.exemptions::adds the inline exemption "// eslint-disable", which may hide a problem that the change caused (AGENTS.md "Exemptions")`,
		"",
	}, "\n")
	if got := checkOutput(t, binary, dir); got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestWatCheck_warningsLeaveTheExitCodeToTheFindings(t *testing.T) {
	binary := buildWat(t)
	dir := guardRepo(t)
	writeTree(t, dir, map[string]string{srcB: eslintLine, "big.bin": strings.Repeat("x", 513*1024)})
	gitRepo(t, dir, "add", ".")

	stdout, stderr, code := runWat(t, binary, dir, cmdCheck)

	if code != 1 || stderr != "" || !strings.Contains(stdout, "files.size: big.bin: ") || !strings.Contains(stdout, eslintWarning) {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q, want 1, the finding and the warning", code, stdout, stderr)
	}
}
