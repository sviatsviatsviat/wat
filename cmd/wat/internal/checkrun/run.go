package checkrun

import (
	"context"
	"fmt"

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
		repo := checksapi.NewRepo(deps.Root, c.Name)
		runErr := c.Run(ctx, repo)
		for _, f := range repo.Findings() {
			findings = true
			_, _ = fmt.Fprintln(deps.Stdout, f)
		}
		if runErr != nil {
			failed = true
			_, _ = fmt.Fprintf(deps.Stderr, "%s: could not check: %v\n", c.Name, runErr)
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
