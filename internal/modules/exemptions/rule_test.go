package exemptions

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
)

const (
	mainBranch      = "main"
	enabledTrue     = "\"enabled\": true,\n"
	enabledFalse    = "\"enabled\": false,\n"
	eslintConfig    = "eslint.config.js"
	hooksJSON       = "plugin/hooks/hooks.json"
	prettierIgnore  = ".prettierignore"
	eslintDisable   = "// eslint-disable-next-line\nrun();"
	inlineReason    = "an inline check exemption"
	claudeSettings  = ".claude/settings.json"
	packageJSON     = "package.json"
	srcFile         = "src/a.ts"
	protectedReason = "a change to .prettierignore, a protected file"
	distDir         = "dist"
	distOut         = "dist\nout"
	distLine        = "dist\n"
	enabledPlugin   = `{ "enabledPlugins": { "lint@tools": true } }`
)

func newSettings() *hookSettings {
	s := defaultHookSettings()
	return &s
}

func jsSettings() *hookSettings {
	s := newSettings()
	s.Code = []string{"*.js", "*.jsx", "*.ts", "*.tsx", "*.mjs", "*.cjs", "*.mts", "*.cts"}
	s.Inline = []string{`(//|/\*)\s*eslint-disable`, `@ts-(ignore|expect-error|nocheck)`, `\b(it|test|describe|suite)(\.\w+)*\.(skip|only|todo)\b`, `\bx(it|describe)\(`}
	s.Protected = []string{prettierIgnore, ".eslintignore"}
	s.Weakening = append(s.Weakening, `["']off["']`, `["']warn["']`, `disableTypeChecked`, `--max-warnings[= ]+[1-9]`, `:\s*false\b`, `--no-verify`, `--passWithNoTests`)
	s.SkipLists = []string{`\bignores\s*:`}
	s.Config = []configEntry{
		{Glob: watConfig, Compare: compareLines},
		{Glob: claudeSettings},
		{Glob: eslintConfig},
		{Glob: "tsconfig*.json"},
		{Glob: hooksJSON},
		{Glob: "eslint/index.mjs"},
		{Glob: packageJSON, Protect: `eslint|tsc|vitest|prettier|check-repo|check:|verify|typecheck|lint|--max-warnings`},
	}
	return s
}

func mustRule(t *testing.T, s *hookSettings) *rule {
	t.Helper()
	r, err := newRule(s)
	if err != nil {
		t.Fatalf("newRule: %v", err)
	}
	return r
}

type suppressionCase struct {
	name, path, removed, added string
	want                       string
}

func checkSuppression(t *testing.T, r *rule, tests []suppressionCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := r.suppression(tt.path, tt.removed, tt.added)
			if (got == "") != (tt.want == "") || !strings.Contains(got, tt.want) {
				t.Fatalf("suppression(%q) = %q, want it to contain %q", tt.path, got, tt.want)
			}
		})
	}
}

func TestRule_suppression(t *testing.T) {
	r := mustRule(t, jsSettings())
	tests := []suppressionCase{
		{name: "disabling the plugin in the project settings", path: claudeSettings, removed: enabledPlugin, added: `{ "enabledPlugins": { "lint@tools": false } }`, want: "a weakening value in .claude/settings.json"},
		{name: "removing the plugin from the project settings", path: claudeSettings, removed: enabledPlugin, added: `{ "enabledPlugins": {} }`, want: `removes "lint@tools"`},
		{name: "removing a hook from hooks.json", path: hooksJSON, removed: `"command": "node guard.mjs"`, want: "removes"},
		{name: "turning a rule off in the shared ESLint config", path: "eslint/index.mjs", removed: `"quality/module-order": ERROR,`, added: `"quality/module-order": "off",`, want: "a weakening value in eslint/index.mjs"},
		{name: "an unrelated JSON file", path: "data/fixture.json", removed: `{ "a": true }`, added: `{ "a": false }`},

		{name: "an inline lint exemption", path: srcFile, removed: "run();", added: eslintDisable, want: inlineReason + " in src/a.ts"},
		{name: "a TypeScript suppression", path: "a/b.tsx", added: "// @ts-expect-error\nx", want: inlineReason},
		{name: "a skipped test", path: "a.test.js", added: `it.skip("x", f)`, want: inlineReason},
		{name: "a disabled suite", path: "a.test.js", added: `xdescribe("x", f)`, want: inlineReason},
		{name: "an exemption that was already there", path: srcFile, removed: eslintDisable, added: "// eslint-disable-next-line\nrun(1);"},
		{name: "a second exemption next to one that was already there", path: srcFile, removed: eslintDisable, added: eslintDisable + "\n" + eslintDisable, want: inlineReason + " in src/a.ts"},
		{name: "an exemption moved within the text", path: srcFile, removed: eslintDisable + "\nrun();", added: "run();\n" + eslintDisable},
		{name: "an exemption in a file that is not code", path: "README.md", added: "// eslint-disable-next-line"},
		{name: "code without an exemption", path: srcFile, removed: "a();", added: "b();"},

		// Protected files.
		{name: "an added line in a protected file", path: prettierIgnore, removed: distLine, added: "dist\nbuild\n", want: protectedReason},
		{name: "a removed line in a protected file", path: prettierIgnore, removed: distOut, added: distDir, want: protectedReason},
		{name: "a comment in a protected file", path: prettierIgnore, removed: distDir, added: "dist\n# why\n", want: protectedReason},
		{name: "a protected file in a directory", path: "sub/.eslintignore", added: "vendor", want: "a change to sub/.eslintignore, a protected file"},
		{name: "a protected file left as it was", path: prettierIgnore, removed: distOut, added: "dist\nout"},

		// Config files.
		{name: "a weakening value that was already there", path: eslintConfig, removed: `rule: "off",`, added: `rule: "off",
other: 1,`},
		{name: "a new weakening value", path: "tsconfig.base.json", removed: `"strict": true`, added: `"strict": true
"noUnused": false`, want: `a weakening value in tsconfig.base.json: "noUnused": false`},
		{name: "a dropped quoted value", path: eslintConfig, removed: `files: ["src/**", 'lib/**']`, added: `files: ["src/**"]`, want: `the change removes "lib/**" from eslint.config.js`},
		{name: "a value kept", path: eslintConfig, removed: `files: ["a", "b"]`, added: `files: ["b", "a", "c"]`},
		{name: "at most three dropped values are named", path: eslintConfig, removed: `"a" "b" "c" "d"`, want: `removes "a", "b", "c" from eslint.config.js`},
		{name: "a dropped value is named once", path: eslintConfig, removed: `"a" "a"`, want: `removes "a" from`},
		{name: "an added value near an ignores list", path: eslintConfig, removed: `ignores: ["dist"]`, added: `ignores: ["dist", "build"]`, want: `the change adds "build" near a skip list in eslint.config.js`},
		{name: "an added value away from a skip list", path: eslintConfig, removed: `files: ["a"]`, added: `files: ["a", "b"]`},
		{name: "package.json: a version bump", path: packageJSON, removed: `"version": "1.0.0", "eslint": "^9"`, added: `"version": "1.0.1", "eslint": "^9"`},
		{name: "package.json: a removed check command", path: packageJSON, removed: `"lint": "eslint ."`, added: `"lint": "echo"`, want: `removes "eslint ."`},
		{name: "package.json: a removed script that is no check", path: packageJSON, removed: `"build": "tsc -b", "start": "node ."`, added: `"build": "tsc -b"`},
		{name: "package.json: an added value near ignores is not judged", path: packageJSON, removed: `"a": "1"`, added: `"a": "1", "ignores": ["x"]`},
		{name: "the first matching config entry decides", path: hooksJSON, removed: `"a"`, added: `"a"`},
	}
	checkSuppression(t, r, tests)
}

func TestRule_suppression_defaults(t *testing.T) {
	r := mustRule(t, newSettings())
	const (
		walEnabled = "\"size\": {\n  \"enabled\": true,\n  \"maxKib\": 512\n}\n"
		hookConfig = `{"hooks":{"Stop":[{"hooks":[{"command":"wat hook --agent claude --event Stop"}]}]}}`
		// wat install quotes a path with a backslash, and JSON stores the quotes and backslashes escaped.
		winHookConfig = `{"hooks":{"Stop":[{"hooks":[{"command":"\"C:\\\\bin\\\\wat.exe\" hook --agent claude --event Stop"}]}]}}`
	)
	tests := []suppressionCase{
		{name: "a check switched off", path: watConfig, removed: walEnabled, added: "\"size\": {\n  \"enabled\": false,\n  \"maxKib\": 512\n}\n", want: `a weakening value in .wat.json: "enabled": false,`},
		{name: "a check switched off with other spacing", path: watConfig, removed: enabledTrue, added: "  \"enabled\":false", want: "a weakening value"},
		{name: "a module switched off", path: watConfig, removed: "\"files\": {\n\"enabled\": true,", added: "\"files\": {\n\"enabled\": false,", want: "a weakening value"},
		{name: "a deleted block", path: watConfig, removed: walEnabled, want: `the change removes "\"size\": {", "\"enabled\": true,", "\"maxKib\": 512" from .wat.json`},
		{name: "a changed limit is a removed line", path: watConfig, removed: walEnabled, added: "\"size\": {\n  \"enabled\": true,\n  \"maxKib\": 9999\n}\n", want: `removes "\"maxKib\": 512"`},
		{name: "a new block", path: watConfig, added: walEnabled},
		{name: "a removed wat hook", path: claudeSettings, removed: hookConfig, added: "{}", want: "removes"},
		{name: "a removed wat hook in the Copilot file", path: ".github/hooks/wat.json", removed: hookConfig, added: "{}", want: "from .github/hooks/wat.json"},
		{name: "a removed wat hook in the Cursor file", path: ".cursor/hooks.json", removed: hookConfig, added: "{}", want: "from .cursor/hooks.json"},
		{name: "a removed quoted Windows wat hook", path: claudeSettings, removed: winHookConfig, added: "{}", want: "wat.exe"},
		{name: "a settings value that is not a wat hook", path: claudeSettings, removed: `{"model":"x"}`, added: "{}"},
		{name: "a file that is not configuration", path: "docs/a.md", removed: enabledTrue, added: enabledFalse},
	}
	checkSuppression(t, r, tests)
}

func TestRule_suppression_protectedLines(t *testing.T) {
	r := mustRule(t, jsSettings())
	const prefix = "a change to .prettierignore, a protected file"
	tests := []struct {
		name, removed, added, want string
	}{
		{name: "an added line", removed: distLine, added: "dist\nbuild\n", want: prefix + `: +"build"`},
		{name: "a removed line", removed: "dist\nout\n", added: distLine, want: prefix + `: -"out"`},
		{name: "a different removed line", removed: "dist\nout\n", added: "out\n", want: prefix + `: -"dist"`},
		{name: "a replaced line", removed: distLine, added: "build\n", want: prefix + `: +"build", -"dist"`},
		{name: "a line named once", removed: "a\n", added: "a\nb\nb\n", want: prefix + `: +"b"`},
		{name: "at most five lines of each kind", removed: "r1\nr2\nr3\nr4\nr5\nr6\nr7\n", added: "a1\na2\na3\na4\na5\na6\n", want: prefix + `: +"a1", +"a2", +"a3", +"a4", +"a5", +1 more, -"r1", -"r2", -"r3", -"r4", -"r5", -2 more`},
		{name: "lines reordered", removed: "a\nb\n", added: "b\na\n", want: prefix},
		{name: "blank space only", removed: "a\n", added: "a\n\n", want: prefix},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := r.suppression(prettierIgnore, tt.removed, tt.added); got != tt.want {
				t.Fatalf("suppression = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRule_suppression_protectedBeforeConfig(t *testing.T) {
	s := newSettings()
	s.Protected = []string{prettierIgnore}
	s.Config = []configEntry{{Glob: prettierIgnore}}
	checkSuppression(t, mustRule(t, s), []suppressionCase{
		{name: "a comment in a file that is also a config file", path: prettierIgnore, removed: distDir, added: "dist\n# why\n", want: protectedReason},
	})
}

func TestRule_empty(t *testing.T) {
	none := func(s *hookSettings) *hookSettings {
		s.Base, s.Weakening, s.Config = mainBranch, nil, nil
		return s
	}
	tests := []struct {
		name  string
		s     *hookSettings
		empty bool
	}{
		{name: "the defaults", s: newSettings()},
		{name: "no config and no patterns", s: none(newSettings()), empty: true},
		{name: "inline patterns without code files", s: none(&hookSettings{Inline: []string{"x"}}), empty: true},
		{name: "code files without inline patterns", s: none(&hookSettings{Code: []string{"*.go"}}), empty: true},
		{name: "inline patterns and code files", s: none(&hookSettings{Code: []string{"*.go"}, Inline: []string{"x"}})},
		{name: "a protected file", s: none(&hookSettings{Protected: []string{".ignore"}})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mustRule(t, tt.s).empty(); got != tt.empty {
				t.Fatalf("empty = %v, want %v", got, tt.empty)
			}
		})
	}
}

func TestRule_findings(t *testing.T) {
	r := mustRule(t, jsSettings())
	got := r.findings([]branch.Change{
		{Path: srcFile, New: eslintDisable, NewExists: true},
		{Path: "README.md", New: "text", NewExists: true},
		{Path: watConfig, Old: enabledTrue, OldExists: true},
	})
	want := []string{"an inline check exemption in src/a.ts", `the change removes "\"enabled\": true," from .wat.json`}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("findings = %q, want %q", got, want)
	}
}

func TestQuoted(t *testing.T) {
	tests := []struct {
		name, text, want string
	}{
		{name: "three kinds of quotes", text: "\"a\" 'b' `c`", want: "a|b|c"},
		{name: "an escaped quote stays inside", text: `"a\"b" 'c'`, want: `a\"b|c`},
		{name: "the other kinds of quotes stay inside", text: `"it's" '"x"'`, want: `it's|"x"`},
		{name: "a string does not span lines", text: "\"a\nb\" 'c'", want: "c"},
		{name: "an unclosed quote is skipped", text: `"a 'b'`, want: "b"},
		{name: "empty strings", text: `"" ''`, want: "|"},
		{name: "no quotes", text: "a b c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := strings.Join(quoted(tt.text), "|"); got != tt.want {
				t.Fatalf("quoted(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}
