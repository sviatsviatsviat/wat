package checkcmd

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/cli"
)

// Cmd is the wat check command, whose arguments Kong parses into it. New builds
// one.
type Cmd struct {
	Deps          `kong:"-"`
	Selectors     []string `arg:"" optional:"" name:"module.check | module.*" help:"what to run; every enabled check when absent"`
	CommitMessage string   `placeholder:"FILE" help:"file with the commit message to check, which git passes to its commit-msg hook as $1"`
}

// New returns the command that runs checks of deps.
func New(deps Deps) Cmd {
	return Cmd{Deps: deps}
}

// Run executes the selected checks and reports findings. It returns an error
// if the selection is invalid or any check could not run.
func (c Cmd) Run() error {
	selected, err := selectChecks(c.Checks, c.Selectors, c.CommitMessage != "")
	if err != nil {
		return fmt.Errorf("wat check: %w", err)
	}
	var message []byte
	if c.CommitMessage != "" {
		if message, err = c.ReadFile(c.CommitMessage); err != nil {
			return fmt.Errorf("wat check: read the commit message: %w", err)
		}
	}

	ctx := context.Background()
	repo := checks.NewRepo(c.Root)
	repo.CommitMessage = string(message)
	var printed int
	var checkErrors []error
	for _, check := range selected {
		runErr := check.Run(ctx, repo)
		findings := repo.Findings()
		for _, f := range findings[printed:] {
			_, _ = fmt.Fprintln(c.Stdout, f)
		}
		printed = len(findings)
		if runErr != nil {
			checkErrors = append(checkErrors, fmt.Errorf("%s: could not check: %w", check.Name, runErr))
		}
	}
	if err := errors.Join(checkErrors...); err != nil {
		return err
	}
	if printed > 0 {
		c.SetResult(cli.ExitFailure)
	}
	return nil
}

const help = `Run the checks that the repository's .wat.json enables, the same way in CI and locally.

With no arguments every enabled check runs. "module.check" runs one check and "module.*" runs the
enabled checks of one module; quote it if your shell expands "*". An argument that matches no
enabled check is a usage error and nothing runs.

A check of the commit message, such as commits.message, runs only with --commit-message. Without
the flag wat leaves it out, and an argument that matches it is a usage error. In a git commit-msg
hook: wat check commits.message --commit-message "$1"

Each finding is printed to stdout as "module.check: where: message". A check that could not do
its work prints "module.check: could not check: <error>" to stderr, and the remaining checks still
run. A check runs when its module and the check are both enabled: a module's "enabled" key
defaults to the module's own default, and a check's to true. A check's object also holds the
options the check declares, and an unknown key or an invalid value is a configuration error.

Without .wat.json every module runs with its defaults.

Exit codes: 0 all checks passed, 1 findings, invalid usage, invalid configuration, or a check could
not run.`

// Help returns the long help of wat check, which Kong prints.
func (Cmd) Help() string { return help }

func selectChecks(available []checks.Check, args []string, hasMessage bool) ([]checks.Check, error) {
	for _, arg := range args {
		if !slices.ContainsFunc(available, func(c checks.Check) bool { return matches(arg, c.Name) }) {
			return nil, fmt.Errorf("no enabled check matches %q: want module.check or module.*", arg)
		}
	}

	var out []checks.Check
	for _, c := range available {
		named := slices.ContainsFunc(args, func(arg string) bool { return matches(arg, c.Name) })
		if !named && len(args) > 0 {
			continue
		}
		if c.NeedsCommitMessage && !hasMessage {
			if named {
				return nil, fmt.Errorf("%s needs --commit-message", c.Name)
			}
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

func matches(arg, name string) bool {
	if module, ok := strings.CutSuffix(arg, ".*"); ok {
		return strings.HasPrefix(name, module+".")
	}
	return arg == name
}
