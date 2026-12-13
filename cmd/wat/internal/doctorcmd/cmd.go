package doctorcmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Cmd is the wat doctor command. New builds one.
type Cmd struct {
	deps    Deps
	agents  *common.Registry
	project shared.Project
	stdout  io.Writer
}

// New returns the command that checks project and the hook configs of agents, and
// reports to stdout.
func New(deps Deps, agents *common.Registry, project shared.Project, stdout io.Writer) Cmd {
	return Cmd{deps: deps, agents: agents, project: project, stdout: stdout}
}

// Run reports on the project. It returns nil, a shared.Status of 4 when a check
// fails, or the project's Err when its Root is empty.
func (c Cmd) Run() error {
	// An empty root means getwd failed, which is no problem of the
	// configuration.
	if c.project.Root == "" {
		return c.project.Err
	}
	results := runChecks(c.deps, c.agents, c.project)

	failed := failCount(results)
	color := colorEnabled(c.deps, c.stdout)
	for _, r := range results {
		printResult(c.stdout, r, color)
	}
	if failed > 0 {
		printFailureSummary(c.stdout, failed, color)
		return shared.Status(exitCheckFailed)
	}
	return nil
}

const help = `Check that the configuration in .wat.json, or the defaults without it, is valid, and that the
installed hook entries match the events the enabled modules register (presence, stale entries,
duplicates, and command validity).

Missing install wiring, a disabled Claude Code hook setting and wat-on-PATH gaps are warnings (hooks
simply will not run). Exits 0 when all checks pass (warnings are allowed). Exits 4 when any check
fails, printing a suggested fix where one is known, and 3 when the working directory cannot be read. Status labels are colored on a terminal;
NO_COLOR disables and FORCE_COLOR forces color.`

// Help returns the long help of wat doctor, which Kong prints.
func (Cmd) Help() string { return help }

const exitCheckFailed = 4

const (
	pass status = iota
	fail
	warn
)

const (
	ansiReset  = "\033[0m"
	ansiGreen  = "\033[32m"
	ansiYellow = "\033[33m"
	ansiRed    = "\033[31m"
)

func colorEnabled(deps Deps, w io.Writer) bool {
	lookup := deps.LookupEnv
	if lookup == nil {
		lookup = os.LookupEnv
	}
	if v, ok := lookup("NO_COLOR"); ok && v != "" {
		return false
	}
	getenv := deps.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	if v := getenv("FORCE_COLOR"); v != "" && v != "0" {
		return true
	}
	if deps.IsTerminal != nil {
		return deps.IsTerminal(w)
	}
	return false
}

func printResult(w io.Writer, r result, color bool) {
	label, ansi := statusLabel(r.status)
	prefix := fmt.Sprintf("%-4s", label)
	if color && ansi != "" {
		prefix = paint(prefix, ansi)
	}
	_, _ = fmt.Fprintf(w, "%s  %-9s  %s\n", prefix, r.group, r.message)
	if r.fix != "" {
		_, _ = fmt.Fprintf(w, "      fix: %s\n", r.fix)
	}
}

func statusLabel(s status) (label, color string) {
	switch s {
	case pass:
		return "PASS", ansiGreen
	case fail:
		return "FAIL", ansiRed
	case warn:
		return "WARN", ansiYellow
	default:
		return "????", ""
	}
}

func paint(text, color string) string {
	return fmt.Sprintf("%s%s%s", color, text, ansiReset)
}

func printFailureSummary(w io.Writer, failCount int, color bool) {
	if failCount <= 0 {
		return
	}
	msg := fmt.Sprintf("wat doctor: %d check(s) failed", failCount)
	if color {
		msg = paint(msg, ansiRed)
	}
	_, _ = fmt.Fprintf(w, "\n%s\n", msg)
}

func failCount(results []result) int {
	n := 0
	for _, r := range results {
		if r.status == fail {
			n++
		}
	}
	return n
}

func runChecks(deps Deps, agents *common.Registry, project shared.Project) []result {
	config := result{
		group:   "config",
		status:  pass,
		message: fmt.Sprintf("%s configuration is valid", shared.WatFile),
	}
	_, statErr := deps.Stat(filepath.Join(project.Root, shared.WatFile))
	switch {
	case project.Err != nil:
		config.status = fail
		config.message = project.Err.Error()
		config.fix = fmt.Sprintf("fix the problems named above in %s and re-run wat doctor", shared.WatFile)
	case errors.Is(statErr, os.ErrNotExist):
		config.message = fmt.Sprintf("no %s in %s; the defaults apply", shared.WatFile, project.Root)
	}
	return append([]result{config}, install(deps, agents, project)...)
}
