package exemptions

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// maxDropped is how many removed values a reason names.
const maxDropped = 3

// rule is the compiled form of settings: what counts as suppressing or
// weakening a check.
type rule struct {
	code        []string
	inline      []*regexp.Regexp
	ignoreFiles []string
	weakening   []*regexp.Regexp
	skipLists   []*regexp.Regexp
	config      []configRule
}

// configRule is a compiled configEntry.
type configRule struct {
	glob string
	// lines compares trimmed lines, not quoted values.
	lines bool
	// protect is nil when every removed value counts.
	protect *regexp.Regexp
}

// newRule compiles s, which Validate accepted. It fails for a pattern that is
// not RE2, so a settings value that skipped Validate is an error, not a rule
// that quietly matches nothing.
func newRule(s *settings) (*rule, error) {
	r := &rule{code: s.Code, ignoreFiles: s.IgnoreFiles}
	var err error
	for _, set := range []struct {
		patterns []string
		into     *[]*regexp.Regexp
	}{{s.Inline, &r.inline}, {s.Weakening, &r.weakening}, {s.SkipLists, &r.skipLists}} {
		if *set.into, err = compileAll(set.patterns); err != nil {
			return nil, err
		}
	}
	for _, c := range s.Config {
		cr := configRule{glob: c.Glob, lines: c.Compare == compareLines}
		if c.Protect != "" {
			if cr.protect, err = regexp.Compile(c.Protect); err != nil {
				return nil, fmt.Errorf("protect %q: %w", c.Protect, err)
			}
		}
		r.config = append(r.config, cr)
	}
	return r, nil
}

// compileAll compiles each pattern.
func compileAll(patterns []string) ([]*regexp.Regexp, error) {
	out := make([]*regexp.Regexp, 0, len(patterns))
	for _, p := range patterns {
		re, err := regexp.Compile(p)
		if err != nil {
			return nil, fmt.Errorf("pattern %q: %w", p, err)
		}
		out = append(out, re)
	}
	return out, nil
}

// empty reports whether the rule can never find anything: no file is a code
// file with an inline pattern, an ignore file or a config file. The guard then
// has no opinion and runs no git.
func (r *rule) empty() bool {
	return (len(r.code) == 0 || len(r.inline) == 0) && len(r.ignoreFiles) == 0 && len(r.config) == 0
}

// suppression returns why replacing removed with added in the file at path,
// a slash-separated path relative to the repository root, suppresses or
// weakens a check, or "" when it does not. Both texts may be fragments of the
// file; a line that is in both is unchanged context.
func (r *rule) suppression(path, removed, added string) string {
	if matchesGlob(r.code, path) && matchesAny(r.inline, added) && !matchesAny(r.inline, removed) {
		return "an inline check exemption in " + path
	}
	if matchesGlob(r.ignoreFiles, path) {
		before := lineSet(removed)
		for _, line := range trimmedLines(added) {
			if line != "" && !strings.HasPrefix(line, "#") && !before[line] {
				return fmt.Sprintf("adding %q to %s skips more files", line, path)
			}
		}
	}
	for _, c := range r.config {
		if consent.GlobMatch(c.glob, path) {
			return r.configSuppression(c, path, removed, added)
		}
	}
	return ""
}

// configSuppression is the part of suppression for a file that configures
// checks, with the entry c that names it.
func (r *rule) configSuppression(c configRule, path, removed, added string) string {
	before := lineSet(removed)
	for _, line := range trimmedLines(added) {
		if !before[line] && matchesAny(r.weakening, line) {
			return fmt.Sprintf("a weakening value in %s: %s", path, line)
		}
	}

	oldValues, newValues := values(c.lines, removed), values(c.lines, added)
	var dropped []string
	for _, v := range oldValues {
		if !slices.Contains(newValues, v) && (c.protect == nil || c.protect.MatchString(v)) {
			dropped = append(dropped, strconv.Quote(v))
		}
	}
	if len(dropped) > 0 {
		return fmt.Sprintf("the change removes %s from %s", strings.Join(dropped[:min(len(dropped), maxDropped)], ", "), path)
	}

	if c.protect == nil && holdsSkipList(r.skipLists, added) {
		for _, v := range newValues {
			if !slices.Contains(oldValues, v) {
				return fmt.Sprintf("the change adds %s near a skip list in %s", strconv.Quote(v), path)
			}
		}
	}
	return ""
}

// findings returns the reasons that suppression gives for the changes, one
// for each changed file that has one, in the order of changes.
func (r *rule) findings(changes []branch.Change) []string {
	var out []string
	for _, c := range changes {
		if why := r.suppression(c.Path, c.Old, c.New); why != "" {
			out = append(out, why)
		}
	}
	return out
}

// matchesGlob reports whether path matches one of globs.
func matchesGlob(globs []string, path string) bool {
	return slices.ContainsFunc(globs, func(g string) bool { return consent.GlobMatch(g, path) })
}

// matchesAny reports whether one of patterns matches text.
func matchesAny(patterns []*regexp.Regexp, text string) bool {
	return slices.ContainsFunc(patterns, func(p *regexp.Regexp) bool { return p.MatchString(text) })
}

// holdsSkipList reports whether a line of text matches one of patterns. The
// patterns are read line by line, so ^ anchors a line's start.
func holdsSkipList(patterns []*regexp.Regexp, text string) bool {
	return slices.ContainsFunc(strings.Split(text, "\n"), func(line string) bool { return matchesAny(patterns, line) })
}

// trimmedLines returns the lines of text without surrounding white space.
func trimmedLines(text string) []string {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSpace(l)
	}
	return lines
}

// lineSet returns the set of trimmed lines of text.
func lineSet(text string) map[string]bool {
	set := make(map[string]bool)
	for _, l := range trimmedLines(text) {
		set[l] = true
	}
	return set
}

// values returns the distinct values of text in order of appearance: its
// trimmed non-blank lines when lines is set, else its quoted strings.
func values(lines bool, text string) []string {
	var all []string
	if lines {
		all = slices.DeleteFunc(trimmedLines(text), func(l string) bool { return l == "" })
	} else {
		all = quoted(text)
	}
	var out []string
	for _, v := range all {
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

// quoted returns the strings between matching ", ' or ` quotes in text,
// without the quotes, in order. A string ends at the next quote of its kind
// that a backslash does not escape and cannot span lines; a quote that opens
// no such string is skipped. It is written by hand because the pattern
// that finds them in JavaScript uses a backreference, which RE2 lacks.
func quoted(text string) []string {
	var out []string
	for i := 0; i < len(text); i++ {
		q := text[i]
		if q != '"' && q != '\'' && q != '`' {
			continue
		}
		if end := closingQuote(text, i); end > 0 {
			out = append(out, text[i+1:end])
			i = end
		}
	}
	return out
}

// closingQuote returns the index of the quote that closes the one at open,
// or -1 when the line ends first.
func closingQuote(text string, open int) int {
	for j := open + 1; j < len(text); j++ {
		switch text[j] {
		case '\n':
			return -1
		case '\\':
			if j+1 < len(text) && text[j+1] != '\n' {
				j++
			}
		case text[open]:
			return j
		}
	}
	return -1
}
