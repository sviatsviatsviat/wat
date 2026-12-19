package guard

import (
	"context"
	"errors"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent/consenttest"
)

const (
	repoRoot  = consenttest.RepoRoot
	watConfig = ".wat.json"
	filePath  = "file_path"
	content   = "content"
	cite      = `(AGENTS.md "Exemptions need the user's consent")`
	askTail   = ". Suppressing or weakening a check needs the user's consent."
	commitCmd = "git commit -m x"
	bash      = "Bash"
	commandIn = "command"
	readme    = "README.md"
	plainText = "text"
)

func noRepo(string) consent.Repo { panic("git must not run") }

func TestPreToolRun(t *testing.T) {
	current := func(_, rel string) (string, error) {
		if rel == watConfig {
			return "{\n  \"size\": {\n    \"enabled\": true,\n    \"exempt\": []\n  }\n}\n", nil
		}
		return "", nil
	}
	withCite := jsSettings()
	withCite.Cite = cite
	tests := []struct {
		name     string
		settings *hookSettings
		event    portable.PreToolEvent
		want     string
	}{
		{
			name: "an inline exemption", settings: jsSettings(),
			event: consenttest.Edit("src/a.ts", "run();", "// eslint-disable-next-line\nrun();"),
			want:  "Guard: an inline check exemption in src/a.ts" + askTail,
		},
		{
			name: "the reason ends with the cite", settings: withCite,
			event: consenttest.Edit("src/a.ts", "run();", "// eslint-disable-next-line\nrun();"),
			want:  "Guard: an inline check exemption in src/a.ts" + askTail + " " + cite,
		},
		{
			name: "a check switched off in wat's own config", settings: newSettings(),
			event: consenttest.Edit(watConfig, `"enabled": true`, `"enabled": false`),
			want:  `Guard: a weakening value in .wat.json: "enabled": false` + askTail,
		},
		{
			name: "a Write that drops the lines of a module file", settings: newSettings(),
			event: consenttest.ToolEvent("Write", map[string]any{filePath: consenttest.Abs(repoRoot + "/" + watConfig), content: ""}),
			want:  `Guard: the change removes "{", "\"size\": {", "\"enabled\": true," from .wat.json` + askTail,
		},
		{name: "a harmless edit", settings: jsSettings(), event: consenttest.Edit("src/a.ts", "a();", "b();")},
		{name: "a Write that keeps the lines", settings: newSettings(), event: consenttest.ToolEvent("Write", map[string]any{filePath: consenttest.Abs(repoRoot + "/" + watConfig), content: "{\n  \"size\": {\n    \"enabled\": true,\n    \"maxKib\": 1,\n    \"exempt\": []\n  }\n}\n"})},
		{name: "a shell command", settings: jsSettings(), event: consenttest.ToolEvent(bash, map[string]any{commandIn: "echo '// eslint-disable' >> src/a.ts"})},
		{name: "a file outside the repository", settings: jsSettings(), event: consenttest.ToolEvent("Edit", map[string]any{filePath: consenttest.Abs("/elsewhere/a.ts"), "old_string": "a", "new_string": "// eslint-disable"})},
		{name: "another tool", settings: jsSettings(), event: consenttest.ToolEvent("Read", map[string]any{filePath: consenttest.Abs(repoRoot + "/src/a.ts")})},
	}
	for _, tt := range tests {
		consenttest.AssertAsk(t, tt.name, preToolRun(tt.settings, current, noRepo), tt.event, tt.want)
	}
}

func TestPreToolRun_bashIsTheCommitGate(t *testing.T) {
	repo := &consenttest.Repo{Result: []branch.Change{{Path: prettierIgnore, Old: distDir, New: distOut, OldExists: true, NewExists: true}}}
	run := preToolRun(jsSettings(), nil, func(string) consent.Repo { return repo })
	event := consenttest.ToolEvent(bash, map[string]any{commandIn: commitCmd})
	consenttest.AssertAsk(t, "a commit", run, event, "Guard: committing changes that need the user's consent: "+protectedReason+".")
}

func TestPreToolRun_errors(t *testing.T) {
	boom := errors.New("boom")
	failing := func(string, string) (string, error) { return "", boom }
	write := consenttest.ToolEvent("Write", map[string]any{filePath: consenttest.Abs(repoRoot + "/a.ts"), content: "x"})

	if _, err := preToolRun(jsSettings(), failing, noRepo)(context.Background(), consenttest.Env(), write); !errors.Is(err, boom) {
		t.Errorf("a file that cannot be read: error = %v, want %v", err, boom)
	}
	bad := newSettings()
	bad.Inline = []string{"("}
	if _, err := preToolRun(bad, failing, noRepo)(context.Background(), consenttest.Env(), write); err == nil {
		t.Error("a pattern that does not compile: error = nil")
	}
	// A guard with nothing to look for reads nothing.
	empty := &hookSettings{}
	if got, err := preToolRun(empty, failing, noRepo)(context.Background(), consenttest.Env(), write); got != nil || err != nil {
		t.Errorf("empty settings: result = %+v, error = %v, want no opinion", got, err)
	}
}
