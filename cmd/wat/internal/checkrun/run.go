package checkrun

import (
	"context"
	"fmt"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// Run executes wat check. args are the selections: "module" selects the
// enabled checks of an enabled module and "module/check" one enabled check.
// With no args every enabled check runs. Selected checks run in module order,
// then check order, whatever the order of args, and a failing check does not
// stop the later ones. Each finding is printed to stdout as
// "module/check: where: message", without "where: " when the finding has no
// location; each check error is printed to stderr as "module/check: could not check: error".
func Run(ctx context.Context, args []string, deps Deps) int {
	root, err := project.ResolveRoot(deps.Project)
	if err != nil {
		_, _ = fmt.Fprintf(deps.Stderr, "wat check: %v\n", err)
		return ExitError
	}
	cfg, err := config.Load(project.Dir(root), deps.Modules, deps.Config)
	if err != nil {
		_, _ = fmt.Fprintf(deps.Stderr, "wat check: %v\n", err)
		return ExitError
	}
	selected, err := selectChecks(cfg, deps.Modules, args)
	if err != nil {
		_, _ = fmt.Fprintf(deps.Stderr, "wat check: %v\n", err)
		return ExitUsage
	}

	var findings, failed bool
	for _, s := range selected {
		fs, runErr := RunCheck(ctx, root, s.module, s.check)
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
	// ExitUsage means an argument names an unknown module or check, or one
	// the repository has not enabled; nothing ran.
	ExitUsage = 1
	// ExitError means the project or its configuration could not be loaded,
	// or a check returned an error. It takes precedence over ExitFindings.
	ExitError = 3
)

// RunCheck runs the enabled check c of the module named moduleName against the
// repository at root, with the settings that Load read into c, and returns the
// findings it reported, in the order it reported them, including those
// reported before it failed. The error is non-nil when the
// check returned one, and names the check ("module/check: could not check:
// ..."). Both wat check and the Env that wat gives a hook run checks through
// it.
func RunCheck(ctx context.Context, root, moduleName string, c checksapi.Check) ([]checksapi.Finding, error) {
	repo := checksapi.NewRepo(root, moduleName, c.Name)
	if err := c.Run(ctx, repo); err != nil {
		return repo.Findings(), fmt.Errorf("%s/%s: could not check: %w", moduleName, c.Name, err)
	}
	return repo.Findings(), nil
}

func formatFinding(f checksapi.Finding) string {
	if f.Where == "" {
		return fmt.Sprintf("%s/%s: %s", f.Module, f.Check, f.Message)
	}
	return fmt.Sprintf("%s/%s: %s: %s", f.Module, f.Check, f.Where, f.Message)
}
