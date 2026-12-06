package checkrun

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
)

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

// Deps holds the injectable dependencies of Run.
type Deps struct {
	// Project locates the repository root.
	Project project.Deps
	// Config reads the module config files.
	Config config.Deps
	// Modules is every module wat knows; config files may only name these.
	Modules []modules.Module
	// Stdout receives findings, one per line.
	Stdout io.Writer
	// Stderr receives usage and configuration errors and the errors checks
	// return.
	Stderr io.Writer
}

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

// RunCheck runs the enabled check c of the module named moduleName against the
// repository at root, giving it c.Options as Repo.Options, and returns the findings it reported, in the order it reported them,
// including those reported before it failed. The error is non-nil when the
// check returned one, and names the check ("module/check: could not check:
// ..."). Both wat check and the Env that wat gives a hook run checks through
// it.
func RunCheck(ctx context.Context, root, moduleName string, c config.EnabledCheck) ([]checksapi.Finding, error) {
	repo := checksapi.NewRepo(root, moduleName, c.Check.Name)
	repo.Options = c.Options
	if err := c.Check.Run(ctx, repo); err != nil {
		return repo.Findings(), fmt.Errorf("%s/%s: could not check: %w", moduleName, c.Check.Name, err)
	}
	return repo.Findings(), nil
}

func formatFinding(f checksapi.Finding) string {
	if f.Where == "" {
		return fmt.Sprintf("%s/%s: %s", f.Module, f.Check, f.Message)
	}
	return fmt.Sprintf("%s/%s: %s: %s", f.Module, f.Check, f.Where, f.Message)
}

type selection struct {
	module string
	check  config.EnabledCheck
}

// selectChecks resolves args against the enabled checks of cfg. all lists
// every module wat knows so that an argument for a module the repository has
// not enabled gets a message that says so.
func selectChecks(cfg *config.Config, all []modules.Module, args []string) ([]selection, error) {
	enabled := make(map[string]config.Enabled, len(cfg.Modules))
	for _, m := range cfg.Modules {
		enabled[m.Module.Name] = m
	}
	known := make(map[string]modules.Module, len(all))
	for _, m := range all {
		known[m.Name] = m
	}

	wholeModule := map[string]bool{}
	wantedChecks := map[string]map[string]bool{}
	for _, arg := range args {
		modName, checkName, hasCheck := strings.Cut(arg, "/")
		if modName == "" || (hasCheck && checkName == "") || strings.Contains(checkName, "/") {
			return nil, fmt.Errorf("invalid argument %q: want module or module/check", arg)
		}
		if _, ok := known[modName]; !ok {
			return nil, fmt.Errorf("unknown module %q", modName)
		}
		e, ok := enabled[modName]
		if !ok {
			return nil, fmt.Errorf("module %q is not enabled: create .wat/%s%s", modName, modName, config.Ext)
		}
		if !hasCheck {
			wholeModule[modName] = true
			continue
		}
		if !hasCheckNamed(known[modName], checkName) {
			return nil, fmt.Errorf("module %q has no check %q", modName, checkName)
		}
		if !slices.ContainsFunc(e.Checks, func(c config.EnabledCheck) bool { return c.Check.Name == checkName }) {
			return nil, fmt.Errorf("check %s/%s is not enabled in .wat/%s%s", modName, checkName, modName, config.Ext)
		}
		if wantedChecks[modName] == nil {
			wantedChecks[modName] = map[string]bool{}
		}
		wantedChecks[modName][checkName] = true
	}

	var out []selection
	for _, m := range cfg.Modules {
		for _, c := range m.Checks {
			if len(args) == 0 || wholeModule[m.Module.Name] || wantedChecks[m.Module.Name][c.Check.Name] {
				out = append(out, selection{module: m.Module.Name, check: c})
			}
		}
	}
	return out, nil
}

func hasCheckNamed(m modules.Module, name string) bool {
	for _, c := range m.Checks {
		if c.Name == name {
			return true
		}
	}
	return false
}
