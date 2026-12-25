package checks

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// Warning is what a check found that may be wrong: a person or a reviewing
// agent judges it, and it fails no run.
type Warning struct {
	// Check is the "module.check" name of the check, which Check.Run sets.
	Check string
	// File is the repository-relative, slash-separated path of the file.
	File string
	// Line is the 1-based line in File, or 0 when no line shows the finding.
	Line int
	// Message says what was found and what it may indicate.
	Message string
}

// String returns the one line that wat check prints: "module.check: warning:
// where: message". A File with a control character is quoted.
func (w Warning) String() string {
	file := w.File
	if strings.ContainsFunc(file, unicode.IsControl) {
		// GitHub Actions runs a line that starts with "::" as a command.
		file = strconv.Quote(file)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s: warning: %s", w.Check, file)
	if w.Line > 0 {
		fmt.Fprintf(&b, ":%d", w.Line)
	}
	fmt.Fprintf(&b, ": %s", w.Message)
	return b.String()
}
