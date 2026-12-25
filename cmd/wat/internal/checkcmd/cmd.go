package checkcmd

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/core/branch"
	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/core/cli"
)

// Cmd is the wat check command, whose arguments Kong parses into it. New builds
// one.
type Cmd struct {
	Deps      `kong:"-"`
	Base      string   `placeholder:"REF" help:"what the branch is compared with, such as origin/main; the base setting of .wat.json when absent"`
	Selectors []string `arg:"" optional:"" name:"module.check | module.*" help:"what to run; every enabled check when absent"`
}

// New returns the command that runs checks of deps.
func New(deps Deps) Cmd {
	return Cmd{Deps: deps}
}

// Run executes the selected checks and reports findings and warnings. It
// returns an error if the selection is invalid or any check could not run.
func (c Cmd) Run() error {
	ctx := context.Background()
	repo := checks.NewRepo(c.Root)
	repo.Base = c.Base
	if repo.Base == "" {
		repo.Base = c.DefaultBase
	}
	available, baseErr := c.available(ctx, repo.Base)
	selected, err := selectChecks(available, c.Selectors)
	if err != nil {
		return fmt.Errorf("wat check: %w", err)
	}
	if errors.Is(baseErr, ErrInvalidRules) {
		if slices.ContainsFunc(selected, func(check checks.Check) bool { return check.Branch }) {
			c.warn(c.ownRules(repo.Base, baseErr))
		}
		baseErr = nil
	}

	var checkErrors []error
	for _, check := range selected {
		if err := c.runCheck(ctx, repo, check, baseErr); err != nil {
			checkErrors = append(checkErrors, fmt.Errorf("%s: could not check: %w", check.Name, err))
		}
	}
	if err := errors.Join(checkErrors...); err != nil {
		return err
	}
	if len(repo.Findings()) > 0 {
		c.SetResult(cli.ExitFailure)
	}
	return nil
}

const help = `Run the checks that the repository's .wat.json enables, the same way in CI and locally.

With no arguments every enabled check runs. "module.check" runs one check and "module.*" runs the
enabled checks of one module; quote it if your shell expands "*". An argument that matches no
enabled check is a usage error and nothing runs.

Each finding is printed to stdout as "module.check: where: message", and each warning as
"module.check: warning: where: message". A warning is for a person or a reviewing agent to judge and
fails nothing. In GitHub Actions each warning is also printed as a ::warning workflow command, which
shows it on the pull request. A check that could not do its work prints "module.check: could not
check: <error>" to stderr, and the remaining checks still run.

A check runs when its module and the check are both enabled: a module's "enabled" key
defaults to the module's own default, and a check's to true. A check's object also holds the
options the check declares, and an unknown key or an invalid value is a configuration error.
Without .wat.json every module runs with its defaults.

guard.exemptions, dependencies.added and decisions.accepted judge what the branch changed since it
left its base, uncommitted and untracked files included. The base is --base, or else the "base" of
.wat.json, "main" by default. In CI pass the base of the pull request, such as origin/main, and
fetch the history up to it: often only the remote branch exists there, and a branch can change its
own "base" setting. A base that names no commit fails these checks. Whether they run, and their
settings, come from the .wat.json of the base, so that a branch cannot switch off its own warnings.
When that file is not valid for this wat, the .wat.json of the branch is used, and a warning says
so.

Exit codes: 0 no findings, warnings or not; 1 findings, invalid usage, invalid configuration, or a
check could not run.`

// Help returns the long help of wat check, which Kong prints.
func (Cmd) Help() string { return help }

func (c Cmd) available(ctx context.Context, base string) ([]checks.Check, error) {
	ofBase, err := c.BaseChecks(ctx, base)
	if errors.Is(err, branch.ErrNoBase) {
		err = fmt.Errorf("%w; pass --base <ref>, such as origin/main, or set \"base\" in %s", err, c.ConfigPath)
	}
	if err != nil {
		return c.Checks, err
	}
	out := slices.DeleteFunc(slices.Clone(c.Checks), func(check checks.Check) bool { return check.Branch })
	for _, check := range ofBase {
		if check.Branch {
			out = append(out, check)
		}
	}
	return out, nil
}

func (c Cmd) ownRules(base string, err error) checks.Warning {
	// A configuration error has a line for each problem.
	problems := strings.ReplaceAll(err.Error(), "\n", "; ")
	return checks.Warning{
		Check:   "wat check",
		File:    c.ConfigPath,
		Message: fmt.Sprintf("the branch is judged by its own rules, which it may have changed, because %s has none that this wat can use: %s", base, problems),
	}
}

func (c Cmd) runCheck(ctx context.Context, repo *checks.Repo, check checks.Check, baseErr error) error {
	if check.Branch && baseErr != nil {
		return baseErr
	}
	findings, warnings := len(repo.Findings()), len(repo.Warnings())
	err := check.Run(ctx, repo)
	for _, f := range repo.Findings()[findings:] {
		_, _ = fmt.Fprintln(c.Stdout, f)
	}
	for _, w := range repo.Warnings()[warnings:] {
		c.warn(w)
	}
	return err
}

func (c Cmd) warn(w checks.Warning) {
	_, _ = fmt.Fprintln(c.Stdout, w)
	// https://docs.github.com/en/actions/reference/workflows-and-actions/variables
	if c.Getenv("GITHUB_ACTIONS") == "true" {
		_, _ = fmt.Fprintln(c.Stdout, annotation(w))
	}
}

func annotation(w checks.Warning) string {
	// The command, and the escaping that the runner reverts:
	// https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands
	// https://github.com/actions/toolkit/blob/main/packages/core/src/command.ts
	data := strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")
	property := strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A", ":", "%3A", ",", "%2C")
	var line string
	if w.Line > 0 {
		line = fmt.Sprintf(",line=%d", w.Line)
	}
	return fmt.Sprintf("::warning file=%s%s,title=%s::%s", property.Replace(w.File), line, property.Replace(w.Check), data.Replace(w.Message))
}

func selectChecks(available []checks.Check, args []string) ([]checks.Check, error) {
	for _, arg := range args {
		if !slices.ContainsFunc(available, func(c checks.Check) bool { return matches(arg, c.Name) }) {
			return nil, fmt.Errorf("no enabled check matches %q: want module.check or module.*", arg)
		}
	}
	if len(args) == 0 {
		return available, nil
	}

	var out []checks.Check
	for _, c := range available {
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
