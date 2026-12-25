package e2e_test

import (
	"strings"
	"testing"
)

const (
	npmAndGoDependencies = `{"added": {"manifest": [
  {"glob": "package.json", "jsonKeys": ["dependencies"]},
  {"glob": "go.mod", "line": "^\\s*(?:require\\s+)?([\\w.~-]+(?:/[\\w.~-]+)+)\\s+v\\S+"}
]}}`
	goModFile       = "go.mod"
	packageJSONFile = "package.json"
)

func dependenciesRepo(t *testing.T) string {
	t.Helper()
	return branchRepo(t, map[string]string{moduleDependencies: npmAndGoDependencies}, map[string]string{
		goModFile:       "module example.com/app\n\ngo 1.24\n\nrequire github.com/a/b v1.0.0\n",
		packageJSONFile: "{\"dependencies\": {\"a\": \"1\"}}\n",
	})
}

func TestWatCheck_dependenciesWarnOfAddedNames(t *testing.T) {
	binary := buildWat(t)
	dir := dependenciesRepo(t)
	writeTree(t, dir, map[string]string{
		goModFile:       "module example.com/app\n\ngo 1.25\n\nrequire github.com/a/b v1.1.0\nrequire github.com/google/uuid v1.6.0\n",
		packageJSONFile: "{\"dependencies\": {\n  \"a\": \"2\",\n  \"lodash\": \"4\"\n}}\n",
	})

	want := strings.Join([]string{
		`dependencies.added: warning: go.mod:6: adds the dependency "github.com/google/uuid", which the project may not need`,
		`dependencies.added: warning: package.json:3: adds the dependency "lodash", which the project may not need`,
		"",
	}, "\n")
	if got := checkOutput(t, binary, dir); got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestWatCheck_aManifestThatDoesNotParseIsNotSilent(t *testing.T) {
	binary := buildWat(t)
	dir := dependenciesRepo(t)
	writeTree(t, dir, map[string]string{packageJSONFile: "{"})

	stdout, stderr, code := runWat(t, binary, dir, cmdCheck)

	if code != 1 || stdout != "" || !strings.HasPrefix(stderr, `dependencies.added: could not check: "package.json": `) {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q, want 1 and the manifest on stderr", code, stdout, stderr)
	}
}
