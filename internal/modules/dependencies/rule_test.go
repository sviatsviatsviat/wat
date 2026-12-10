package dependencies

import (
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

const (
	packageJSON = "package.json"
	goModFile   = "go.mod"
	// npmAdd and pkgSet are a JavaScript repository's patterns, written for RE2: the
	// negative lookahead of the first became a character class.
	npmAdd = `\bp?npm\s+(install|i|add|in)\b[^&|;]*\s[^-\s&|;][^\s&|;]*`
	pkgSet = `\bp?npm\s+pkg\s+set\s+(dev|peer|optional)?[dD]ependencies`
	goGet  = `\bgo\s+get\s`
	// goModLine reads a requirement of a go.mod, in a block or on its own line.
	goModLine = `^\s*(?:require\s+)?([\w.~-]+(?:/[\w.~-]+)+)\s+v\S+`
)

var jsKeys = []string{"dependencies", "devDependencies", "peerDependencies", "optionalDependencies"}

// newTestRule returns the rule of the JavaScript and Go examples.
func newTestRule(t *testing.T) *rule {
	t.Helper()
	r, err := newRule(&settings{
		Commands: []string{npmAdd, pkgSet, goGet},
		Manifest: []manifestEntry{
			{Glob: packageJSON, JSONKeys: jsKeys},
			{Glob: goModFile, Line: goModLine},
		},
	})
	if err != nil {
		t.Fatalf("newRule: %v", err)
	}
	return r
}

func TestRule_command(t *testing.T) {
	r := newTestRule(t)
	tests := []struct {
		command string
		adds    bool
	}{
		{"pnpm add lodash", true},
		{"pnpm add lodash 2>&1", true},
		{"npm install left-pad", true},
		{"npm i -D left-pad", true},
		{"npm install --save-dev left-pad", true},
		{"cd app && npm install lodash", true},
		{"npm pkg set devDependencies.x=1", true},
		{"npm pkg set dependencies.x=1", true},
		{"go get github.com/x/y@latest", true},
		{"go get\tgithub.com/x/y", true},
		{"pnpm install", false},
		{"pnpm install 2>&1", false},
		{"pnpm install >&2", false},
		{"pnpm install > /dev/null", false},
		{"pnpm install >>/dev/null 2>&1", false},
		{"pnpm install 2>&1 2>&1", false},
		{"pnpm install &>/dev/null", false},
		{"pnpm install 2>&1 | tail", false},
		{"pnpm install --frozen-lockfile", false},
		{"npm install && echo lodash", false},
		{"npm run build", false},
		{"go build ./...", false},
		{"go get", false},
		{"echo hi", false},
	}
	for _, tt := range tests {
		t.Run(tt.command, func(t *testing.T) {
			want := ""
			if tt.adds {
				want = "the command may add a dependency: " + tt.command
			}
			if got := r.command(tt.command); got != want {
				t.Errorf("command = %q, want %q", got, want)
			}
		})
	}
}

func TestRule_command_redirectToAFileStays(t *testing.T) {
	r := newTestRule(t)
	if got := r.command("pnpm install > out.log"); got == "" {
		t.Error("a redirection to a file is a package name; command = \"\", want a reason")
	}
}

func TestRule_empty(t *testing.T) {
	if r, _ := newRule(settingtest.New[settings]()); !r.empty() {
		t.Error("the defaults: empty = false, want true")
	}
	if r := newTestRule(t); r.empty() {
		t.Error("the examples: empty = true, want false")
	}
}

func TestManifest_gain(t *testing.T) {
	r := newTestRule(t)
	const pkg = `{"name":"a","dependencies":{"a":"1"},"devDependencies":{"d":"1"}}`
	const mod = "module x\n\ngo 1.24\n\nrequire github.com/a/b v1.0.0\n"
	tests := []struct {
		name          string
		path          string
		before, after string
		want          string
	}{
		{"a new dependency", packageJSON, pkg, `{"dependencies":{"a":"1","z":"1","b":"1"},"devDependencies":{"d":"1"}}`, "package.json gains b, z"},
		{"a new peer dependency", packageJSON, pkg, `{"dependencies":{"a":"1"},"devDependencies":{"d":"1"},"peerDependencies":{"p":"1"}}`, "package.json gains p"},
		{"a dependency that moves", packageJSON, pkg, `{"dependencies":{"a":"1","d":"1"}}`, ""},
		{"a version bump", packageJSON, pkg, `{"dependencies":{"a":"2"},"devDependencies":{"d":"1"}}`, ""},
		{"a field that is no dependency list", packageJSON, pkg, `{"dependencies":{"a":"1"},"devDependencies":{"d":"1"},"scripts":{"new":"x"}}`, ""},
		{"a field that is not an object", packageJSON, pkg, `{"dependencies":"x","devDependencies":null}`, ""},
		{"the before text does not parse", packageJSON, `{`, pkg, ""},
		{"the after text does not parse", packageJSON, pkg, `{"dependencies":{"new":"1"}`, ""},
		{"a text that is not an object", packageJSON, pkg, `[]`, ""},
		{"a text that is null", packageJSON, pkg, `null`, ""},
		{"a new requirement", goModFile, mod, mod + "require github.com/c/d v0.2.0\n", "go.mod gains github.com/c/d"},
		{"requirements in a block", goModFile, mod, "module x\n\nrequire (\n\tgithub.com/a/b v1.0.0\n\tgolang.org/x/y v0.1.0 // indirect\n\tgithub.com/c/d v0.2.0\n)\n", "go.mod gains github.com/c/d, golang.org/x/y"},
		{"a requirement version bump", goModFile, mod, "module x\n\nrequire github.com/a/b v1.1.0\n", ""},
		{"a line that names no dependency", goModFile, mod, mod + "go 1.25\ntoolchain go1.25.1\n", ""},
		{"a file that did not exist", goModFile, "", mod, "go.mod gains github.com/a/b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, ok := r.manifestFor(tt.path)
			if !ok {
				t.Fatalf("no manifest for %s", tt.path)
			}
			if got := m.gain(tt.path, tt.before, tt.after); got != tt.want {
				t.Errorf("gain = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRule_manifestFor(t *testing.T) {
	r := newTestRule(t)
	for path, want := range map[string]bool{packageJSON: true, "web/package.json": true, goModFile: true, "go.sum": false, "README.md": false} {
		if _, got := r.manifestFor(path); got != want {
			t.Errorf("manifestFor(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestManifest_names_sortsAndDeduplicates(t *testing.T) {
	r := newTestRule(t)
	m, _ := r.manifestFor(packageJSON)
	got, ok := m.names(`{"devDependencies":{"b":"1","a":"1"},"dependencies":{"b":"1"}}`)
	if want := []string{"a", "b"}; !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("names = %v, %v, want %v", got, ok, want)
	}
}

func TestNewRule_rejectsAPatternThatSkippedValidate(t *testing.T) {
	for _, s := range []*settings{
		{Commands: []string{"("}},
		{Manifest: []manifestEntry{{Glob: goModFile, Line: "("}}},
	} {
		if _, err := newRule(s); err == nil {
			t.Errorf("newRule(%+v): error = nil", s)
		}
	}
}
