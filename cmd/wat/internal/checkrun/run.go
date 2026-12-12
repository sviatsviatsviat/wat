package checkrun

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// Run executes wat check for args, each "module.check" or "module.*"; none
// selects every enabled check. It prints findings and check errors and returns
// the exit code.
func Run(ctx context.Context, args []string, deps Deps) int {
	if deps.ProjectErr != nil {
		_, _ = fmt.Fprintf(deps.Stderr, "wat check: %v\n", deps.ProjectErr)
		return ExitError
	}
	selected, err := selectChecks(deps.Checks, args)
	if err != nil {
		_, _ = fmt.Fprintf(deps.Stderr, "wat check: %v\n", err)
		return ExitUsage
	}

	var findings, failed bool
	for _, c := range selected {
		fs, runErr := RunCheck(ctx, deps.Root, c)
		for _, f := range fs {
			findings = true
			_, _ = fmt.Fprintln(deps.Stdout, f)
		}
		if runErr != nil {
			failed = true
			_, _ = fmt.Fprintln(deps.Stderr, runErr)
		}
	}
	switch {
	case failed:
		return ExitError
	case findings:
		return ExitFindings
	}
	return ExitOK
}

// Exit codes returned by Run.
const (
	// ExitOK means every selected check ran and none reported a finding.
	ExitOK = 0
	// ExitFindings means at least one check reported a finding and none
	// failed to run. It equals ExitUsage by design.
	ExitFindings = 1
	// ExitUsage means an argument names no check, or names a check the
	// repository has not enabled; nothing ran.
	ExitUsage = 1
	// ExitError means the project or its configuration could not be loaded,
	// or a check returned an error. It takes precedence over ExitFindings.
	ExitError = 3
)

// RunCheck runs c against the repository at root and returns its findings,
// including those reported before it failed. The error names the check.
func RunCheck(ctx context.Context, root string, c checksapi.Check) ([]checksapi.Finding, error) {
	repo := checksapi.NewRepo(root, c.Name)
	if err := c.Run(ctx, repo); err != nil {
		return repo.Findings(), fmt.Errorf("%s: could not check: %w", c.Name, err)
	}
	return repo.Findings(), nil
}

func selectChecks(checks []checksapi.Check, args []string) ([]checksapi.Check, error) {
	wanted := map[string]bool{}
	for _, arg := range args {
		if prefix, ok := strings.CutSuffix(arg, "*"); ok && strings.HasSuffix(prefix, ".") {
			matched := false
			for _, c := range checks {
				if strings.HasPrefix(c.Name, prefix) {
					wanted[c.Name], matched = true, true
				}
			}
			if !matched {
				return nil, fmt.Errorf("no check matches %q", arg)
			}
			continue
		}
		i := slices.IndexFunc(checks, func(c checksapi.Check) bool { return c.Name == arg })
		if i < 0 {
			return nil, fmt.Errorf("no check %q: want module.check or module.*", arg)
		}
		if !checks[i].Enabled() {
			return nil, fmt.Errorf("check %s is not enabled in .wat.json", arg)
		}
		wanted[arg] = true
	}

	var out []checksapi.Check
	for _, c := range checks {
		if c.Enabled() && (len(args) == 0 || wanted[c.Name]) {
			out = append(out, c)
		}
	}
	return out, nil
}
