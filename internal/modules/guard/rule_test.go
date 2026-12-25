package guard

import (
	"regexp"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/branch"
)

const (
	enabledTrue     = "\"enabled\": true,\n"
	enabledFalse    = "\"enabled\": false,\n"
	eslintConfig    = "eslint.config.js"
	hooksJSON       = "plugin/hooks/hooks.json"
	prettierIgnore  = ".prettierignore"
	eslintDisable   = "// eslint-disable-next-line\nrun();"
	disableAdded    = `adds the inline exemption "// eslint-disable"`
	claudeSettings  = ".claude/settings.json"
	packageJSON     = "package.json"
	srcFile         = "src/a.ts"
	protectedReason = "the branch changed a protected file"
	distDir         = "dist"
	distOut         = "dist\nout"
	enabledPlugin   = `{ "enabledPlugins": { "lint@tools": true } }`
)

func jsSettings() exemptionSettings {
	s := defaultExemptionSettings()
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

func mustRule(t *testing.T, s exemptionSettings) *rule {
	t.Helper()
	r, err := newRule(s)
	if err != nil {
		t.Fatalf("newRule: %v", err)
	}
	return r
}

type judgeCase struct {
	name, path, removed, added string
	line                       int
	want                       string
}

func checkJudge(t *testing.T, r *rule, tests []judgeCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found := r.judge(branch.Change{Path: tt.path, Old: tt.removed, New: tt.added, OldExists: true, NewExists: true})
			if found != (tt.want != "") || got.line != tt.line || !strings.Contains(got.text, tt.want) {
				t.Fatalf("judge(%q) = %+v, %t, want line %d and a text with %q", tt.path, got, found, tt.line, tt.want)
			}
		})
	}
}

func TestRule_judge(t *testing.T) {
	r := mustRule(t, jsSettings())
	tests := []judgeCase{
		{name: "disabling the plugin in the project settings", path: claudeSettings, removed: enabledPlugin, added: `{ "enabledPlugins": { "lint@tools": false } }`, line: 1, want: `adds the weakening value "{ \"enabledPlugins\": { \"lint@tools\": false } }"`},
		{name: "removing the plugin from the project settings", path: claudeSettings, removed: enabledPlugin, added: `{ "enabledPlugins": {} }`, want: `no longer holds "lint@tools"`},
		{name: "removing a hook from hooks.json", path: hooksJSON, removed: `"command": "node guard.mjs"`, want: `no longer holds "command", "node guard.mjs"`},
		{name: "turning a rule off in the shared ESLint config", path: "eslint/index.mjs", removed: `"quality/module-order": ERROR,`, added: `"quality/module-order": "off",`, line: 1, want: `adds the weakening value "\"quality/module-order\": \"off\","`},
		{name: "an unrelated JSON file", path: "data/fixture.json", removed: `{ "a": true }`, added: `{ "a": false }`},

		{name: "an inline lint exemption", path: srcFile, removed: "run();", added: eslintDisable, line: 1, want: disableAdded},
		{name: "a TypeScript suppression", path: "a/b.tsx", added: "// @ts-expect-error\nx", line: 1, want: `adds the inline exemption "@ts-expect-error"`},
		{name: "a skipped test", path: "a.test.js", added: `it.skip("x", f)`, line: 1, want: `adds the inline exemption "it.skip"`},
		{name: "a disabled suite", path: "a.test.js", added: `xdescribe("x", f)`, line: 1, want: `adds the inline exemption "xdescribe("`},
		{name: "an exemption that was already there", path: srcFile, removed: eslintDisable, added: "// eslint-disable-next-line\nrun(1);"},
		{name: "a second exemption next to one that was already there", path: srcFile, removed: eslintDisable, added: eslintDisable + "\n" + eslintDisable, line: 3, want: disableAdded},
		{name: "an exemption moved within the text", path: srcFile, removed: eslintDisable + "\nrun();", added: "run();\n" + eslintDisable},
		{name: "an exemption in a file that is not code", path: readme, added: "// eslint-disable-next-line"},
		{name: "code without an exemption", path: srcFile, removed: "a();", added: "b();"},

		// Protected files.
		{name: "an added line in a protected file", path: prettierIgnore, removed: "dist\n", added: "dist\nbuild\n", want: protectedReason},
		{name: "a removed line in a protected file", path: prettierIgnore, removed: distOut, added: distDir, want: protectedReason},
		{name: "a comment in a protected file", path: prettierIgnore, removed: distDir, added: "dist\n# why\n", want: protectedReason},
		{name: "a protected file in a directory", path: "sub/.eslintignore", added: "vendor", want: protectedReason},

		// Config files.
		{name: "a weakening value that was already there", path: eslintConfig, removed: `rule: "off",`, added: `rule: "off",
other: 1,`},
		{name: "a new weakening value", path: "tsconfig.base.json", removed: `"strict": true`, added: `"strict": true
"noUnused": false`, line: 2, want: `adds the weakening value "\"noUnused\": false"`},
		{name: "a dropped quoted value", path: eslintConfig, removed: `files: ["src/**", 'lib/**']`, added: `files: ["src/**"]`, want: `no longer holds "lib/**", so`},
		{name: "a value kept", path: eslintConfig, removed: `files: ["a", "b"]`, added: `files: ["b", "a", "c"]`},
		{name: "at most three dropped values are named", path: eslintConfig, removed: `"a" "b" "c" "d"`, want: `no longer holds "a", "b", "c", so`},
		{name: "a dropped value is named once", path: eslintConfig, removed: `"a" "a"`, want: `no longer holds "a", so`},
		{name: "an added value near an ignores list", path: eslintConfig, removed: `ignores: ["dist"]`, added: `ignores: ["dist", "build"]`, line: 1, want: `adds "build" near a skip list`},
		{name: "an added value away from a skip list", path: eslintConfig, removed: `files: ["a"]`, added: `files: ["a", "b"]`},
		{name: "package.json: a version bump", path: packageJSON, removed: `"version": "1.0.0", "eslint": "^9"`, added: `"version": "1.0.1", "eslint": "^9"`},
		{name: "package.json: a removed check command", path: packageJSON, removed: `"lint": "eslint ."`, added: `"lint": "echo"`, want: `no longer holds "eslint ."`},
		{name: "package.json: a removed script that is no check", path: packageJSON, removed: `"build": "tsc -b", "start": "node ."`, added: `"build": "tsc -b"`},
		{name: "package.json: an added value near ignores is not judged", path: packageJSON, removed: `"a": "1"`, added: `"a": "1", "ignores": ["x"]`},
		{name: "the first matching config entry decides", path: hooksJSON, removed: `"a"`, added: `"a"`},
	}
	checkJudge(t, r, tests)
}

func TestRule_judge_defaults(t *testing.T) {
	r := mustRule(t, defaultExemptionSettings())
	const walEnabled = "\"size\": {\n  \"enabled\": true,\n  \"maxKib\": 512\n}\n"
	tests := []judgeCase{
		{name: "a check switched off", path: watConfig, removed: walEnabled, added: "\"size\": {\n  \"enabled\": false,\n  \"maxKib\": 512\n}\n", line: 2, want: `adds the weakening value "\"enabled\": false,"`},
		{name: "a check switched off with other spacing", path: watConfig, removed: enabledTrue, added: "  \"enabled\":false", line: 1, want: `adds the weakening value "\"enabled\":false"`},
		{name: "a module switched off", path: watConfig, removed: "\"files\": {\n\"enabled\": true,", added: "\"files\": {\n\"enabled\": false,", line: 2, want: `adds the weakening value "\"enabled\": false,"`},
		{name: "a deleted block", path: watConfig, removed: walEnabled, want: `no longer holds "\"size\": {", "\"enabled\": true,", "\"maxKib\": 512"`},
		{name: "a changed limit is a removed line", path: watConfig, removed: walEnabled, added: "\"size\": {\n  \"enabled\": true,\n  \"maxKib\": 9999\n}\n", want: `no longer holds "\"maxKib\": 512"`},
		{name: "a new block", path: watConfig, added: walEnabled},
		{name: "a file that is not configuration", path: "docs/a.md", removed: enabledTrue, added: enabledFalse},
	}
	checkJudge(t, r, tests)
}

func TestRule_judge_protectedBeforeConfig(t *testing.T) {
	s := defaultExemptionSettings()
	s.Protected = []string{prettierIgnore}
	s.Config = []configEntry{{Glob: prettierIgnore}}
	checkJudge(t, mustRule(t, s), []judgeCase{
		{name: "a comment in a file that is also a config file", path: prettierIgnore, removed: distDir, added: "dist\n# why\n", want: protectedReason},
	})
}

func TestRule_judge_filesThatCameOrWent(t *testing.T) {
	r := mustRule(t, jsSettings())
	tests := []struct {
		name   string
		change branch.Change
		want   string
	}{
		{name: "an empty protected file added", change: branch.Change{Path: prettierIgnore, NewExists: true}, want: "the branch added a protected file"},
		{name: "a protected file deleted", change: branch.Change{Path: prettierIgnore, Old: distDir, OldExists: true}, want: "the branch deleted a protected file"},
		{name: "a config file deleted", change: branch.Change{Path: watConfig, Old: enabledTrue, OldExists: true}, want: `no longer holds "\"enabled\": true,"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, found := r.judge(tt.change); !found || got.line != 0 || !strings.Contains(got.text, tt.want) {
				t.Fatalf("judge = %+v, %t, want no line and a text with %q", got, found, tt.want)
			}
		})
	}
}

func TestAddedMatch(t *testing.T) {
	patterns := []*regexp.Regexp{regexp.MustCompile(`eslint-disable`), regexp.MustCompile(`@ts-ignore`), regexp.MustCompile(`\s#\s*noqa`)}
	const (
		disable = "eslint-disable"
		known   = "b eslint-disable\n"
		first   = "a eslint-disable\n"
	)
	tests := []struct {
		name, before, after string
		want                value
		found               bool
	}{
		{name: "the first of an empty file", after: "a\nb eslint-disable\n", want: value{disable, 2}, found: true},
		{name: "a new one above a known one", before: known, after: "a eslint-disable\nb eslint-disable\n", want: value{disable, 1}, found: true},
		{name: "a new one below a known one that moved", before: known, after: "x\n  b eslint-disable\na @ts-ignore\n", want: value{"@ts-ignore", 3}, found: true},
		{name: "a copy of a known line", before: known, after: "b eslint-disable\nb eslint-disable\n", want: value{disable, 2}, found: true},
		{name: "one that moved", before: "a eslint-disable\nb\n", after: "b\na eslint-disable\n"},
		{name: "one in place of another", before: first, after: "x\nb @ts-ignore\n", want: value{"@ts-ignore", 2}, found: true},
		{name: "one on a line that changed", before: first, after: "c eslint-disable\n"},
		{name: "a match that starts with the line break before it", before: "x\n", after: "x\n# noqa\n", want: value{"# noqa", 2}, found: true},
		{name: "one removed", before: first, after: "a\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, found := addedMatch(patterns, tt.before, tt.after); got != tt.want || found != tt.found {
				t.Fatalf("addedMatch = %+v, %t, want %+v, %t", got, found, tt.want, tt.found)
			}
		})
	}
}
