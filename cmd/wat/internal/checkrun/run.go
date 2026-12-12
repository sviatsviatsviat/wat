package checkrun

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// Run executes wat check for args, each "module.check" or "module.*", or all
// enabled checks for none. It returns 0, 1 for findings or a bad argument, or 3
// for errors.
func Run(ctx context.Context, args []string, deps Deps) int {
	if deps.ProjectErr != nil {
		_, _ = fmt.Fprintf(deps.Stderr, "wat check: %v\n", deps.ProjectErr)
		return exitError
	}
	selected, err := selectChecks(deps.Checks, args)
	if err != nil {
		_, _ = fmt.Fprintf(deps.Stderr, "wat check: %v\n", err)
		return exitUsage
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
		return exitError
	case findings:
		return exitFindings
	}
	return exitOK
}

const (
	exitOK       = 0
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
