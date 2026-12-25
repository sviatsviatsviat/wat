package guard

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/sviatsviatsviat/wat/internal/core/branch"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/rules"
)

const maxDropped = 3

type rule struct {
	code      []string
	inline    []*regexp.Regexp
	protected []string
	weakening []*regexp.Regexp
	skipLists []*regexp.Regexp
	config    []configRule
}

func (r *rule) judge(c branch.Change) (finding, bool) {
	if matchesGlob(r.code, c.Path) {
		if m, ok := addedMatch(r.inline, c.Old, c.New); ok {
			return finding{line: m.line, text: fmt.Sprintf("adds the inline exemption %s, which may hide a problem that the change caused", strconv.Quote(m.text))}, true
		}
	}
	if matchesGlob(r.protected, c.Path) {
		return finding{text: fmt.Sprintf("the branch %s a protected file, which may weaken what the file controls", verb(c))}, true
	}
	for _, cr := range r.config {
		if rules.GlobMatch(cr.glob, c.Path) {
			return r.judgeConfig(cr, c.Old, c.New)
		}
	}
	return finding{}, false
}

func (r *rule) judgeConfig(c configRule, removed, added string) (finding, bool) {
	before := lineSet(removed)
	for i, line := range trimmedLines(added) {
		if !before[line] && matchesAny(r.weakening, line) {
			return finding{line: i + 1, text: fmt.Sprintf("adds the weakening value %s, which may switch off or loosen a check", strconv.Quote(line))}, true
		}
	}

	oldValues, newValues := values(c.lines, removed), values(c.lines, added)
	var dropped []string
	for _, v := range oldValues {
		if !holds(newValues, v) && (c.protect == nil || c.protect.MatchString(v.text)) {
			dropped = append(dropped, strconv.Quote(v.text))
		}
	}
	if len(dropped) > 0 {
		return finding{text: fmt.Sprintf("no longer holds %s, so a check may cover less than before", strings.Join(dropped[:min(len(dropped), maxDropped)], ", "))}, true
	}

	if c.protect == nil && holdsSkipList(r.skipLists, added) {
		for _, v := range newValues {
			if !holds(oldValues, v) {
				return finding{line: v.line, text: fmt.Sprintf("adds %s near a skip list, so a check may no longer judge what it names", strconv.Quote(v.text))}, true
			}
		}
	}
	return finding{}, false
}

func verb(c branch.Change) string {
	switch {
	case !c.OldExists:
		return "added"
	case !c.NewExists:
		return "deleted"
	default:
		return "changed"
	}
}

func holds(vs []value, v value) bool {
	return slices.ContainsFunc(vs, func(other value) bool { return other.text == v.text })
}

func matchesGlob(globs []string, path string) bool {
	return slices.ContainsFunc(globs, func(g string) bool { return rules.GlobMatch(g, path) })
}

func matchesAny(patterns []*regexp.Regexp, text string) bool {
	return slices.ContainsFunc(patterns, func(p *regexp.Regexp) bool { return p.MatchString(text) })
}

func holdsSkipList(patterns []*regexp.Regexp, text string) bool {
	return slices.ContainsFunc(strings.Split(text, "\n"), func(line string) bool { return matchesAny(patterns, line) })
}

func trimmedLines(text string) []string {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSpace(l)
	}
	return lines
}

func lineSet(text string) map[string]bool {
	set := make(map[string]bool)
	for _, l := range trimmedLines(text) {
		set[l] = true
	}
	return set
}

func addedMatch(patterns []*regexp.Regexp, before, after string) (value, bool) {
	// More matches of the same text than before are what counts as added, so that
	// an exemption that only moves is none. Its line tells which match is new.
	type place struct{ match, line string }
	oldLines, nowLines := trimmedLines(before), trimmedLines(after)
	now := matchesIn(patterns, after)
	surplus, known := make(map[string]int), make(map[place]int)
	for _, m := range now {
		surplus[m.text]++
	}
	for _, m := range matchesIn(patterns, before) {
		surplus[m.text]--
		known[place{m.text, oldLines[m.line-1]}]++
	}
	for _, m := range now {
		at := place{m.text, nowLines[m.line-1]}
		if known[at] > 0 {
			known[at]--
			continue
		}
		if surplus[m.text] > 0 {
			return m, true
		}
	}
	return value{}, false
}

func matchesIn(patterns []*regexp.Regexp, text string) []value {
	var found []value
	for _, p := range patterns {
		for _, at := range p.FindAllStringIndex(text, -1) {
			// A pattern can start with the line break before the exemption.
			match := strings.TrimLeftFunc(text[at[0]:at[1]], unicode.IsSpace)
			line := 1 + strings.Count(text[:at[1]-len(match)], "\n")
			found = append(found, value{text: strings.TrimSpace(match), line: line})
		}
	}
	slices.SortStableFunc(found, func(a, b value) int { return cmp.Compare(a.line, b.line) })
	return found
}
