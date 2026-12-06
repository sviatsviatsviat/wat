package e2e_test

import (
	"path/filepath"
	"testing"
)

const (
	dependenciesTOML = "dependencies.toml"
	// pnpmAndGoDependencies holds an npm command pattern of a JavaScript repository and a
	// go.mod manifest, with the defaults for everything else.
	pnpmAndGoDependencies = `[hooks]
commands = ['\bp?npm\s+(install|i|add|in)\b[^&|;]*\s[^-\s&|;][^\s&|;]*']

[[hooks.manifest]]
glob = "go.mod"
line = '^\s*(?:require\s+)?([\w.~-]+(?:/[\w.~-]+)+)\s+v\S+'
`
	goMod = "module example.com/app\n\ngo 1.24\n"
)

func TestWatHook_dependenciesAsks(t *testing.T) {
	binary := buildWat(t)
	dir := moduleProject(t, map[string]string{dependenciesTOML: pnpmAndGoDependencies})
	writeTree(t, dir, map[string]string{"go.mod": goMod})
	goModPath := filepath.Join(dir, "go.mod")

	tests := []struct {
		name  string
		tool  string
		input map[string]any
		want  string
	}{
		{
			name: "a command that adds a package", tool: "Bash",
			input: map[string]any{"command": "pnpm add lodash 2>&1"},
			want:  "Dependency guard: the command may add a dependency: pnpm add lodash 2>&1. A new dependency needs the user's approval.",
		},
		{
			name: "an edit that adds a requirement", tool: toolEdit,
			input: map[string]any{filePathKey: goModPath, oldStringKey: "go 1.24\n", newStringKey: "go 1.24\n\nrequire github.com/google/uuid v1.6.0\n"},
			want:  "Dependency guard: go.mod gains github.com/google/uuid. A new dependency needs the user's approval.",
		},
		{
			name: "a command that only redirects", tool: "Bash",
			input: map[string]any{"command": "pnpm install 2>&1"},
		},
		{
			name: "an edit that adds no requirement", tool: toolEdit,
			input: map[string]any{filePathKey: goModPath, oldStringKey: "go 1.24", newStringKey: "go 1.25"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, code := claudeHook(t, binary, dir, hookPreTool, map[string]any{
				toolNameKey:   tt.tool,
				toolInputKey:  tt.input,
				"tool_use_id": "t1",
			})
			if tt.want == "" {
				silent(t, tt.name, stdout, stderr, code)
				return
			}
			decision, reason := permissionOf(t, stdout, stderr, code)
			if decision != decisionAsk || reason != tt.want {
				t.Fatalf("decision = %q, reason = %q, want an ask with %q", decision, reason, tt.want)
			}
		})
	}
}
