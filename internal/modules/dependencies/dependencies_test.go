package dependencies

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

const (
	repoRoot  = consenttest.RepoRoot
	askTail   = ". A new dependency needs the user's approval."
	cite      = `(AGENTS.md "Dependencies")`
	pkgBase   = `{"dependencies":{"a":"1"}}`
	filePath  = "file_path"
	otherFile = "other.json"
	// badManifest is a package.json in the repository whose text is not JSON.
	badManifest = "bad/package.json"
)

// toolEvent returns a PreTool event for the native tool with the input, in
// which the file_path is relative to the repository root.
func toolEvent(native string, input map[string]any) pretool.Event {
	if p, ok := input[filePath].(string); ok {
		input[filePath] = consenttest.Abs(fmt.Sprintf("%s/%s", repoRoot, p))
	}
	raw, err := json.Marshal(input)
	if err != nil {
		panic(err)
	}
	return pretool.Event{Tool: model.NewToolCall(native, raw, "")}
}

func bash(command string) pretool.Event {
	return toolEvent("Bash", map[string]any{"command": command})
}

func edit(path, oldText, newText string) pretool.Event {
	return toolEvent("Edit", map[string]any{filePath: path, "old_string": oldText, "new_string": newText})
}

func write(path, content string) pretool.Event {
	return toolEvent("Write", map[string]any{filePath: path, "content": content})
}

// preToolCase is one call and the reason that the guard asks with, or "" when
// it has no opinion.
type preToolCase struct {
	name  string
	event pretool.Event
	want  string
}

func preToolCases() []preToolCase {
	const adds = "Dependency guard: the command may add a dependency: "
	return []preToolCase{
		{"a command that adds a package", bash("pnpm add lodash 2>&1"), adds + "pnpm add lodash 2>&1" + askTail},
		{"a Go command", bash("go get github.com/x/y"), adds + "go get github.com/x/y" + askTail},
		{"an Edit that adds a package", edit(packageJSON, `"a":"1"`, `"a":"1","b":"2"`), "Dependency guard: package.json gains b" + askTail},
		{"a Write that adds two packages", write(packageJSON, `{"dependencies":{"z":"1","a":"1","m":"1"}}`), "Dependency guard: package.json gains m, z" + askTail},
		{
			"an Edit that carries the whole new file",
			toolEvent("Edit", map[string]any{filePath: packageJSON, "content": `{"dependencies":{"a":"1","c":"1"}}`}),
			"Dependency guard: package.json gains c" + askTail,
		},
		{"an Edit that adds a requirement", edit(goModFile, "v1.0.0\n", "v1.0.0\nrequire github.com/c/d v0.1.0\n"), "Dependency guard: go.mod gains github.com/c/d" + askTail},
		{"a command that adds nothing", bash("pnpm install 2>&1"), ""},
		{"an Edit of an old string that is not there", edit(packageJSON, "nope", `"b":"1"`), ""},
		{"an Edit that bumps a version", edit(packageJSON, `"1"`, `"2"`), ""},
		{"an Edit that breaks the JSON", edit(packageJSON, `"a":"1"`, `"a":"1","b"`), ""},
		{"a manifest that does not parse", write(badManifest, pkgBase), ""},
		{"a file that is no manifest", write(otherFile, pkgBase), ""},
		{"a file outside the repository", write("../x/package.json", `{"dependencies":{"b":"1"}}`), ""},
		{"another tool", toolEvent("Read", map[string]any{filePath: packageJSON}), ""},
	}
}

func TestPreToolRun(t *testing.T) {
	files := map[string]string{packageJSON: pkgBase, goModFile: "module x\n\nrequire github.com/a/b v1.0.0\n", badManifest: "{", otherFile: ""}
	current := func(_, rel string) (string, error) {
		text, ok := files[rel]
		if !ok {
			return "", fmt.Errorf("unexpected read of %s", rel)
		}
		return text, nil
	}
	for _, tt := range preToolCases() {
		t.Run(tt.name, func(t *testing.T) {
			got, err := preToolRun(newSettings(t), current)(context.Background(), consenttest.Env{}, tt.event)
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
			if reason := askReason(got); reason != tt.want {
				t.Fatalf("reason = %q, want %q", reason, tt.want)
			}
		})
	}
}

// askReason returns the reason of an ask result and "" for no opinion.
func askReason(r *pretool.Result) string {
	if r == nil {
		return ""
	}
	return r.Reason
}

func TestPreToolRun_citeEndsTheReason(t *testing.T) {
	s := newSettings(t)
	s.Cite = cite
	got, err := preToolRun(s, consent.ReadFile)(context.Background(), consenttest.Env{}, bash("npm install lodash"))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	want := "Dependency guard: the command may add a dependency: npm install lodash" + askTail + " " + cite
	if reason := askReason(got); reason != want {
		t.Fatalf("reason = %q, want %q", reason, want)
	}
}

// newSettings returns the settings of the JavaScript and Go examples.
func newSettings(t *testing.T) *settings {
	t.Helper()
	s := &settings{
		Commands: []string{npmAdd, pkgSet, goGet},
		Manifest: []manifestEntry{{Glob: packageJSON, JSONKeys: jsKeys}, {Glob: goModFile, Line: goModLine}},
	}
	return s
}

// emptySettings returns the defaults, which name no command or manifest.
func emptySettings() *settings {
	s := defaultSettings()
	return &s
}

func TestPreToolRun_errors(t *testing.T) {
	boom := errors.New("boom")
	failing := func(string, string) (string, error) { return "", boom }
	event := edit(packageJSON, "a", "b")

	if _, err := preToolRun(newSettings(t), failing)(context.Background(), consenttest.Env{}, event); !errors.Is(err, boom) {
		t.Errorf("a manifest that cannot be read: error = %v, want %v", err, boom)
	}
	if _, err := preToolRun(&settings{Commands: []string{"("}}, failing)(context.Background(), consenttest.Env{}, event); err == nil {
		t.Error("a pattern that does not compile: error = nil")
	}
	// A guard with nothing to look for reads nothing.
	if got, err := preToolRun(emptySettings(), failing)(context.Background(), consenttest.Env{}, event); got != nil || err != nil {
		t.Errorf("empty settings: result = %+v, error = %v, want no opinion", got, err)
	}
}

func TestRegister(t *testing.T) {
	src := &settingtest.Source{Tables: map[string]string{"hooks": `{"commands": ["^npm install"]}`}}
	r := hooktest.Registered(t, Register, settingtest.Config{moduleName: src}, moduleName)
	hooks := r.Hooks()
	if len(r.Checks()) != 0 || len(hooks) != 1 || len(src.Errs) != 0 {
		t.Fatalf("checks = %+v, hooks = %v with errors %v, want one hook", r.Checks(), hooks, src.Errs)
	}
	// The PreTool hook guards with the commands its table set.
	run := hooktest.Unwrapped(hooks[0]).(pretool.Hook).Run
	got, err := run(context.Background(), consenttest.Env{}, bash("npm install lodash"))
	if err != nil || askReason(got) == "" {
		t.Fatalf("Run = %+v, %v, want an ask for the configured command", got, err)
	}
}
