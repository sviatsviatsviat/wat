package doctorcmd

import (
	"fmt"
	"io"
	"os"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Cmd is the wat doctor command. New builds one.
type Cmd struct {
	Deps `kong:"-"`
}

// New returns the command that checks the project of deps and the hook configs of
// its agents.
func New(deps Deps) Cmd {
	return Cmd{Deps: deps}
}

// Run reports on the project. It returns nil, a shared.Status of 4 when a check
// fails, or the project's Err when its Root is empty.
func (c Cmd) Run() error {
	// An empty root means getwd failed, which is no problem of the
	// configuration.
	if c.Project.Root == "" {
		return c.Project.Err
	}
	results := runChecks(c.Deps, c.Project)

	failed := failCount(results)
	color := colorEnabled(c.Deps, c.Stdout)
	for _, r := range results {
		printResult(c.Stdout, r, color)
	}
	if failed > 0 {
		printFailureSummary(c.Stdout, failed, color)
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

func printResult(w io.Writer, r common.Diagnosis, color bool) {
	label, ansi := statusLabel(r.Level)
	prefix := fmt.Sprintf("%-4s", label)
	if color && ansi != "" {
		prefix = paint(prefix, ansi)
	}
	_, _ = fmt.Fprintf(w, "%s  %-9s  %s\n", prefix, r.Subject, r.Message)
	if r.Fix != "" {
		_, _ = fmt.Fprintf(w, "      fix: %s\n", r.Fix)
	}
}

func statusLabel(s common.Level) (label, color string) {
	switch s {
	case common.Pass:
		return "PASS", ansiGreen
	case common.Fail:
		return "FAIL", ansiRed
	case common.Warn:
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

func failCount(results []common.Diagnosis) int {
	n := 0
	for _, r := range results {
		if r.Level == common.Fail {
			n++
		}
	}
	return n
}
