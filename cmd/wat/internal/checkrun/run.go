package checkrun

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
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
	selected, err := selectChecks(cfg, args)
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
// repository at root, with the settings c was built with, and returns the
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

// selectChecks resolves args against the enabled checks of cfg. An argument
// for a module or check that cfg knows but the repository has not enabled gets
// a message that says so.
func selectChecks(cfg *config.Config, args []string) ([]selection, error) {
	byName := make(map[string]modules.Module, len(cfg.Modules))
	for _, m := range cfg.Modules {
		byName[m.Name] = m
	}

	wholeModule := map[string]bool{}
	wantedChecks := map[string]map[string]bool{}
	for _, arg := range args {
		modName, checkName, hasCheck := strings.Cut(arg, "/")
		if modName == "" || (hasCheck && checkName == "") || strings.Contains(checkName, "/") {
			return nil, fmt.Errorf("invalid argument %q: want module or module/check", arg)
		}
		m, ok := byName[modName]
		if !ok {
			return nil, fmt.Errorf("unknown module %q", modName)
		}
		if !m.Enabled() {
			return nil, fmt.Errorf("module %q is not enabled: create .wat/%s%s", modName, modName, config.Ext)
		}
		if !hasCheck {
			wholeModule[modName] = true
			continue
		}
		i := slices.IndexFunc(m.Checks, func(c checksapi.Check) bool { return c.Name == checkName })
		if i < 0 {
			return nil, fmt.Errorf("module %q has no check %q", modName, checkName)
		}
		if !m.Checks[i].Enabled() {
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
			if c.Enabled() && (len(args) == 0 || wholeModule[m.Name] || wantedChecks[m.Name][c.Name]) {
				out = append(out, selection{module: m.Name, check: c})
			}
		}
	}
	return out, nil
}

type selection struct {
	module string
	check  checksapi.Check
}
