package checkrun

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// Run executes wat check. args select "module" (every enabled check of an
// enabled module) or "module/check"; with none, every enabled check runs, in
// module then check order, and a failure does not stop the rest. Findings go
// to stdout as "module/check: where: message" (without "where: " when
// unlocated), check errors to stderr as "module/check: could not check:
// error".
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
			_, _ = fmt.Fprintln(deps.Stdout, formatFinding(f))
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
	// ExitUsage means an argument names a module without an enabled check,
	// a check its module does not have, or one the repository has not
	// enabled; nothing ran.
	ExitUsage = 1
	// ExitError means the project or its configuration could not be loaded,
	// or a check returned an error. It takes precedence over ExitFindings.
	ExitError = 3
)

// RunCheck runs the enabled check c against the repository at root, with the
// settings c was built with, and returns the findings it reported, in the
// order it reported them, including those reported before it failed. The
// error is non-nil when the check returned one, and names the check
// ("module/check: could not check: ...").
func RunCheck(ctx context.Context, root string, c checksapi.Check) ([]checksapi.Finding, error) {
	repo := checksapi.NewRepo(root, c.Name)
	if err := c.Run(ctx, repo); err != nil {
		return repo.Findings(), fmt.Errorf("%s: could not check: %w", c.Name, err)
	}
	return repo.Findings(), nil
}

func formatFinding(f checksapi.Finding) string {
	if f.Where == "" {
		return fmt.Sprintf("%s: %s", f.Check, f.Message)
	}
	return fmt.Sprintf("%s: %s: %s", f.Check, f.Where, f.Message)
}

// selectChecks resolves args against the checks of every module, enabled or
// not: "module/check" names one check and "module" every check of the module.
// A module with no check, whether missing or hook-only, gets one message; a
// check that is not enabled gets a message that says so.
func selectChecks(checks []checksapi.Check, args []string) ([]checksapi.Check, error) {
	wanted := map[string]bool{}
	for _, arg := range args {
		modName, checkName, hasCheck := strings.Cut(arg, "/")
		if modName == "" || (hasCheck && checkName == "") || strings.Contains(checkName, "/") {
			return nil, fmt.Errorf("invalid argument %q: want module or module/check", arg)
		}
		if !slices.ContainsFunc(checks, func(c checksapi.Check) bool { return moduleOf(c) == modName }) {
			return nil, fmt.Errorf("module %q has no enabled checks", modName)
		}
		wanted[arg] = true
		if !hasCheck {
			continue
		}
		i := slices.IndexFunc(checks, func(c checksapi.Check) bool { return c.Name == arg })
		if i < 0 {
			return nil, fmt.Errorf("module %q has no check %q", modName, checkName)
		}
		if !checks[i].Enabled() {
			return nil, fmt.Errorf("check %s is not enabled in .wat.json", arg)
		}
	}

	var out []checksapi.Check
	for _, c := range checks {
		if c.Enabled() && (len(args) == 0 || wanted[moduleOf(c)] || wanted[c.Name]) {
			out = append(out, c)
		}
	}
	return out, nil
}

// moduleOf returns the part of the name of c before its "/".
func moduleOf(c checksapi.Check) string {
	module, _, _ := strings.Cut(c.Name, "/")
	return module
}
