package checkcmd

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/exitstatus"
	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// Cmd is the wat check command, whose arguments Kong parses into it. New builds
// one.
type Cmd struct {
	deps      Deps
	Selectors []string `arg:"" optional:"" name:"module.check | module.*" help:"what to run; every enabled check when absent"`
}

// New returns the command that runs checks of deps.
func New(deps Deps) Cmd {
	return Cmd{deps: deps}
}

// Run executes the selected checks. It returns nil, or an exitstatus.Status: 1
// for findings or a selector that matches no check, 3 for errors.
func (c Cmd) Run() error {
	if c.deps.ProjectErr != nil {
		_, _ = fmt.Fprintf(c.deps.Stderr, "wat check: %v\n", c.deps.ProjectErr)
		return exitstatus.Status(exitError)
	}
	selected, err := selectChecks(c.deps.Checks, c.Selectors)
	if err != nil {
		_, _ = fmt.Fprintf(c.deps.Stderr, "wat check: %v\n", err)
		return exitstatus.Status(exitUsage)
	}

	ctx := context.Background()
	var findings, failed bool
	for _, check := range selected {
		repo := checksapi.NewRepo(c.deps.Root, check.Name)
		runErr := check.Run(ctx, repo)
		for _, f := range repo.Findings() {
			findings = true
			_, _ = fmt.Fprintln(c.deps.Stdout, f)
		}
		if runErr != nil {
			failed = true
			_, _ = fmt.Fprintf(c.deps.Stderr, "%s: could not check: %v\n", check.Name, runErr)
		}
	}
	switch {
	case failed:
		return exitstatus.Status(exitError)
	case findings:
		return exitstatus.Status(exitFindings)
	}
	return nil
}

const help = `Run the checks that the repository's .wat.json enables, the same way in CI and locally.

With no arguments every enabled check runs. "module.check" runs one check and "module.*" runs the
enabled checks of one module; quote it if your shell expands "*". An argument that matches no
enabled check is a usage error and nothing runs.

Each finding is printed to stdout as "module.check: where: message". A check that could not do
its work prints "module.check: could not check: <error>" to stderr, and the remaining checks still
run. A check runs when its module and the check are both enabled: a module's "enabled" key
defaults to the module's own default, and a check's to true. A check's object also holds the
options the check declares, and an unknown key or an invalid value is a configuration error.

Without .wat.json every module runs with its defaults.

Exit codes: 0 no findings, 1 findings or invalid usage, 3 a check could not run, or invalid
configuration.`

// Help returns the long help of wat check, which Kong prints.
func (Cmd) Help() string { return help }

const (
	exitFindings = 1
	exitUsage    = 1
	exitError    = 3
)

func selectChecks(checks []checksapi.Check, args []string) ([]checksapi.Check, error) {
	for _, arg := range args {
		if !slices.ContainsFunc(checks, func(c checksapi.Check) bool { return matches(arg, c.Name) }) {
			return nil, fmt.Errorf("no enabled check matches %q: want module.check or module.*", arg)
		}
	}
	if len(args) == 0 {
		return checks, nil
	}

	var out []checksapi.Check
	for _, c := range checks {
		if slices.ContainsFunc(args, func(arg string) bool { return matches(arg, c.Name) }) {
			out = append(out, c)
		}
	}
	return out, nil
}

func matches(arg, name string) bool {
	if module, ok := strings.CutSuffix(arg, ".*"); ok {
		return strings.HasPrefix(name, module+".")
	}
	return arg == name
}
