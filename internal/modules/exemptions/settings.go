package exemptions

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// The values of a config entry's compare key.
const (
	compareQuoted = "quoted"
	compareLines  = "lines"
)

// protectWat is the protect pattern of the entries for the hook commands that
// wat install writes. It is the part of "<wat> hook --agent ..." that holds
// for every spelling of the program, including a quoted Windows path, which
// the JSON stores escaped.
const protectWat = "hook --agent "

// settings are the hook settings of the exemptions module: the [hooks] table
// of .wat/exemptions.toml. Every pattern is a Go RE2 regular expression, so
// there is no lookaround, and every glob is read by consent.GlobMatch.
type settings struct {
	// Base is the branch whose merge base with HEAD the Stop scan measures from.
	// It is not empty.
	Base string
	// Cite is text appended to the guard's reasons, such as a pointer to the
	// rule that asks for consent. Empty appends nothing.
	Cite string
	// Code lists globs of the source files whose inline exemptions count. Empty
	// means no file does.
	Code []string
	// Inline lists RE2 patterns of an inline exemption: text in a code file
	// that switches a check off for some code. An empty list finds none.
	Inline []string
	// IgnoreFiles lists globs of the files whose every added line, other than
	// a blank line or a # comment, widens a skip list. Empty means no file.
	IgnoreFiles []string
	// Weakening lists RE2 patterns of an added line in a config file that
	// weakens a check. An empty list finds none.
	Weakening []string
	// SkipLists lists RE2 patterns of a line in a config file that holds a
	// skip list. An empty list finds none.
	SkipLists []string
	// Config lists the files that configure checks. An empty list means no
	// file is a config file.
	Config []configEntry
}

// configEntry is one [[hooks.config]] table: a file that configures checks.
type configEntry struct {
	// Glob matches the repository-relative path of the file. It is not empty.
	Glob string
	// Compare is how the file's old and new text are compared for values that
	// went missing: compareQuoted compares quoted strings, compareLines
	// trimmed non-blank lines. Empty means compareQuoted.
	Compare string
	// Protect is an RE2 pattern that the removed values must match to count.
	// Empty counts every removed value, and the rule that flags an added
	// value near a skip list applies; a non-empty Protect switches that rule
	// off for the file.
	Protect string
}

// NewSettings returns the settings of the exemptions module at their
// defaults: they protect wat's own configuration and nothing else. It is the
// Settings function of the module.
func NewSettings() setting.Settings { return setting.New[settings]() }

// Bind declares the keys of the module's [hooks] table.
func (s *settings) Bind(b *setting.Binder) {
	b.String("base", &s.Base, "main", "The branch the Stop scan compares the working tree with.", setting.NotEmpty)
	b.String("cite", &s.Cite, "", "Text the guard's reasons end with, such as the repository rule that asks for consent. Empty adds nothing.")
	b.Strings("code", &s.Code, []string{}, `Globs of source files whose inline exemptions count, such as "*.ts".`, consent.GlobCheck)
	b.Strings("inline", &s.Inline, []string{}, `RE2 patterns of an inline exemption in an added text, such as "@ts-ignore".`, consent.PatternCheck)
	b.Strings("ignore-files", &s.IgnoreFiles, []string{}, `Globs of files in which every added non-blank line that does not start with # widens a skip list, such as ".prettierignore".`, consent.GlobCheck)
	b.Strings("weakening", &s.Weakening, []string{`^enabled\s*=\s*false`}, "RE2 patterns of an added line in a config file that weakens a check.", consent.PatternCheck)
	b.Strings("skip-lists", &s.SkipLists, []string{}, "RE2 patterns of a line in a config file that holds a skip list, near which an added value counts.", consent.PatternCheck)
	setting.Tables(b, "config", &s.Config, []configEntry{
		{Glob: ".wat/*.toml", Compare: compareLines},
		{Glob: ".claude/settings.json", Protect: protectWat},
		{Glob: ".github/hooks/wat.json", Protect: protectWat},
		{Glob: ".cursor/hooks.json", Protect: protectWat},
	}, `Files that configure checks; repeatable. compare is "quoted" (the default) to compare quoted values or "lines" to compare trimmed non-blank lines. When protect (RE2) is set, only removed values that match it count.`, bindConfigEntry)
}

// bindConfigEntry declares the keys of one [[hooks.config]] table.
func bindConfigEntry(b *setting.Binder, e *configEntry) {
	b.String("glob", &e.Glob, "", "", setting.NotEmpty, consent.GlobCheck)
	b.String("compare", &e.Compare, "", "", checkCompare)
	b.String("protect", &e.Protect, "", "", consent.PatternCheck)
}

// checkCompare rejects a compare other than "quoted", "lines" and the empty
// default.
func checkCompare(compare string) error {
	if compare != "" && compare != compareQuoted && compare != compareLines {
		return fmt.Errorf("must be %q or %q, not %q", compareQuoted, compareLines, compare)
	}
	return nil
}
