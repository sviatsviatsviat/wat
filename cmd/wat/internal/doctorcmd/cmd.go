package doctorcmd

import (
	"fmt"
	"io"
	"os"

	"github.com/sviatsviatsviat/wat/internal/core/doctor"
)

// Cmd is the wat doctor command. New builds one.
type Cmd struct {
	Deps `kong:"-"`
}

// New returns the command that checks the project of deps and reports the old
// hook entries in the configs of its agents.
func New(deps Deps) Cmd {
	return Cmd{Deps: deps}
}

// Run reports on the project. It returns an error when the working directory
// could not be determined.
func (c Cmd) Run() error {
	// An empty root means getwd failed, which is no problem of the
	// configuration.
	if c.Root == "" {
		if c.LoadErr == nil {
			return nil
		}
		return fmt.Errorf("wat: error: %w", c.LoadErr)
	}
	results := runChecks(c.Deps)

	failed := failCount(results)
	color := colorEnabled(c.Deps, c.Stdout)
	for _, r := range results {
		printResult(c.Stdout, r, color)
	}
	if failed > 0 {
		printFailureSummary(c.Stdout, failed, color)
		c.SetResult(exitCheckFailed)
	}
	return nil
}

const help = `Check that the configuration in .wat.json, or the defaults without it, is valid, and report the
wat hook entries that remain in the configuration of Claude Code, GitHub Copilot and Cursor. wat installs
no hook of its own, so every entry it manages is a leftover of a release up to v0.10.0. An entry whose
command contains "hook --agent " but does not parse, or names another agent, also fails the check: wat
install keeps it, so fix it by hand.

wat not found on PATH is a warning. Exits 0 when all checks pass (warnings are allowed). Exits 4 when any
check fails, printing a suggested fix where one is known, and 1 when the working directory cannot be read.
Status labels are colored on a terminal; NO_COLOR disables and FORCE_COLOR forces color.`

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

func printResult(w io.Writer, r doctor.Diagnosis, color bool) {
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

func statusLabel(s doctor.Level) (label, color string) {
	switch s {
	case doctor.Pass:
		return "PASS", ansiGreen
	case doctor.Fail:
		return "FAIL", ansiRed
	case doctor.Warn:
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

func failCount(results []doctor.Diagnosis) int {
	n := 0
	for _, r := range results {
		if r.Level == doctor.Fail {
			n++
		}
	}
	return n
}
