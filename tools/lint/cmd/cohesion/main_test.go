package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/moduletest"
)

const unit = `package main

import "strings"

// The words.
var (
	hello = "hello"
	world = "world"
)

func main() { greet() }

// greet prints the words.
func greet() {
	print(upper(hello), upper(world)) // trailing
}

// upper shouts.
func upper(s string) string { return strings.ToUpper(s) }

func init() { greet() }
`

const (
	mainGo     = "main.go"
	minHelpers = "-min-helpers"
	usage      = "usage: cohesion"
)

func TestRun_fix(t *testing.T) {
	t.Parallel()
	dir := moduletest.Write(t, map[string]string{mainGo: unit})
	var stdout, stderr strings.Builder
	if code := run([]string{"-fix", minHelpers, "1", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d: %s%s", code, &stdout, &stderr)
	}
	got, err := os.ReadFile(filepath.Join(dir, "greet.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`import "strings"`, "// The words.\nvar (", "// greet prints the words.\nfunc greet() {", "// trailing", "// upper shouts.",
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("greet.go lacks %q:\n%s", want, got)
		}
	}
}

// borrowing is a module whose one finding is for -cross.
var borrowing = map[string]string{
	mainGo:       "package main\n\nimport \"m/lib\"\n\nfunc main() { lib.Run() }\n",
	"lib/lib.go": "package lib\n\nfunc Run() {}\n",
}

func TestRun(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name           string
		args           []string
		files          map[string]string
		code           int
		stdout, stderr string
	}{
		{name: "findings", args: []string{minHelpers, "1"}, code: 1, stdout: "func greet and its 1 helpers"},
		{name: "within the limits"},
		{name: "another package unreported", files: borrowing},
		{name: "another package with -cross", args: []string{"-cross"}, files: borrowing, code: 1, stdout: "exported func Run is used only by main"},
		{name: "help", args: []string{"-h"}, stderr: usage},
		{name: "no helpers make a unit", args: []string{minHelpers, "0"}, code: 2, stderr: usage},
		{name: "two directories", args: []string{"a", "b"}, code: 2, stderr: usage},
		{name: "no such module", args: []string{"missing"}, code: 2, stderr: "cohesion:"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			args := tc.args
			if len(args) < 3 && (len(args) == 0 || args[len(args)-1] != "missing") {
				files := tc.files
				if files == nil {
					files = map[string]string{mainGo: unit}
				}
				args = append(args, moduletest.Write(t, files))
			}
			var stdout, stderr strings.Builder
			code := run(args, &stdout, &stderr)
			if code != tc.code || !holds(stdout.String(), tc.stdout) || !holds(stderr.String(), tc.stderr) {
				t.Errorf("run = %d, stdout %q, stderr %q", code, &stdout, &stderr)
			}
		})
	}
}

// holds reports whether got contains want, or is empty when want is.
func holds(got, want string) bool {
	if want == "" {
		return got == ""
	}
	return strings.Contains(got, want)
}
