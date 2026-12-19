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

const (
	maxDropped = 3
	maxChanged = 5
)

type rule struct {
	code      []string
	inline    []*regexp.Regexp
	protected []string
	weakening []*regexp.Regexp
	skipLists []*regexp.Regexp
	config    []configRule
}

func (r *rule) empty() bool {
	return (len(r.code) == 0 || len(r.inline) == 0) && len(r.protected) == 0 && len(r.config) == 0
}

func (r *rule) suppression(path, removed, added string) string {
	if matchesGlob(r.code, path) && countMatches(r.inline, added) > countMatches(r.inline, removed) {
		return "an inline check exemption in " + path
	}
	if matchesGlob(r.protected, path) && removed != added {
		return fmt.Sprintf("a change to %s, a protected file%s", path, changedLines(removed, added))
	}
	for _, c := range r.config {
		if consent.GlobMatch(c.glob, path) {
			return r.configSuppression(c, path, removed, added)
		}
	}
	return ""
}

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

func (r *rule) findings(changes []branch.Change) []string {
	var out []string
	for _, c := range changes {
		if why := r.suppression(c.Path, c.Old, c.New); why != "" {
			out = append(out, why)
		}
	}
	return out
}

func changedLines(removed, added string) string {
	// A finding with the same text counts as reported, so the lines make a
	// different change a new finding; the cap keeps a large change short.
	var parts []string
	for _, side := range []struct{ sign, from, without string }{{"+", added, removed}, {"-", removed, added}} {
		without := lineSet(side.without)
		var lines []string
		for _, l := range trimmedLines(side.from) {
			if l != "" && !without[l] && !slices.Contains(lines, l) {
				lines = append(lines, l)
			}
		}
		for _, l := range lines[:min(len(lines), maxChanged)] {
			parts = append(parts, side.sign+strconv.Quote(l))
		}
		if len(lines) > maxChanged {
			parts = append(parts, fmt.Sprintf("%s%d more", side.sign, len(lines)-maxChanged))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return ": " + strings.Join(parts, ", ")
}

func matchesGlob(globs []string, path string) bool {
	return slices.ContainsFunc(globs, func(g string) bool { return consent.GlobMatch(g, path) })
}

func matchesAny(patterns []*regexp.Regexp, text string) bool {
	return slices.ContainsFunc(patterns, func(p *regexp.Regexp) bool { return p.MatchString(text) })
}

func countMatches(patterns []*regexp.Regexp, text string) int {
	n := 0
	for _, p := range patterns {
		n += len(p.FindAllStringIndex(text, -1))
	}
	return n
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
