package decisions

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// checkRecords judges the records in the dir setting. A project without the
// directory passes, unless a record is kept elsewhere. Findings come in the
// order of the rules: location, names, numbering, then each record's own, in
// file name order.
func checkRecords(ctx context.Context, repo *checksapi.Repo, s *recordsSettings) error {
	dir := s.dir()
	if err := checkLocation(ctx, repo, dir); err != nil {
		return err
	}
	entries, err := fs.ReadDir(repo.FS, dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	numbers := map[string]string{}
	var records []record
	for _, entry := range entries {
		where := path.Join(dir, entry.Name())
		match := fileName.FindStringSubmatch(entry.Name())
		if match == nil || !entry.Type().IsRegular() {
			repo.Fail(where, "must be a file named NNNN-title-with-dashes.md")
			continue
		}
		if first, used := numbers[match[1]]; used {
			repo.Fail(where, fmt.Sprintf("number %s is already used by %s", match[1], first))
		} else {
			numbers[match[1]] = entry.Name()
		}
		data, err := fs.ReadFile(repo.FS, where)
		if err != nil {
			return err
		}
		source := withoutComments(string(data))
		records = append(records, record{path: where, source: source, text: prose(source)})
	}
	checkNumbering(repo, dir, numbers)
	for _, r := range records {
		checkSourceReferences(repo, r)
		checkSections(repo, r)
		checkOptions(repo, r)
		checkOutcome(repo, r)
		checkPlaceholders(repo, r)
		checkReferences(repo, r, numbers)
	}
	return nil
}

// prose returns markdown without its HTML comments, fenced code blocks and
// inline code.
func prose(markdown string) string {
	return codeSpan.ReplaceAllString(markdown, "")
}

// codeSpan is a fenced code block or inline code, whose text is not
// prose.
var codeSpan = regexp.MustCompile("(?s)```.*?```|`[^`\\n]*`")

var htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)

var spaces = regexp.MustCompile(`\s+`)

// listItem is a bullet item with its indented continuation lines; its
// first group is the item's text.
var listItem = regexp.MustCompile(`(?m)^[*-] (.*(?:\n[ \t]+\S.*)*)`)

// marked is a part of a record that marks its content as code or as a
// link target.
var marked = regexp.MustCompile("(?s)```.*?```|`[^`\\n]*`|\\]\\([^)]*\\)")

// withoutComments returns markdown without its HTML comments.
func withoutComments(markdown string) string {
	return htmlComment.ReplaceAllString(markdown, "")
}

// collapsed returns text with each run of whitespace turned into one space
// and no whitespace at either end.
func collapsed(text string) string {
	return strings.TrimSpace(spaces.ReplaceAllString(text, " "))
}

// sectionOf returns the text under the line that is heading, up to the next
// line that starts a section of its level ("## "). The bool is false when no
// line is heading, ignoring trailing whitespace.
func sectionOf(text, heading string) (string, bool) {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if strings.TrimRightFunc(line, unicode.IsSpace) != heading {
			continue
		}
		rest := lines[i+1:]
		for j, next := range rest {
			if strings.HasPrefix(next, "## ") {
				rest = rest[:j]
				break
			}
		}
		return strings.Join(rest, "\n"), true
	}
	return "", false
}

// listItems returns the items of the bullet lists in text, each with its
// wrapped lines joined by single spaces.
func listItems(text string) []string {
	var items []string
	for _, m := range listItem.FindAllStringSubmatch(text, -1) {
		items = append(items, collapsed(m[1]))
	}
	return items
}

const headingOptions = "## Considered Options"

const headingOutcome = "## Decision Outcome"

const headingProsCons = "## Pros and Cons of the Options"

// unfilledItem starts the list item that the template leaves for more
// entries.
const unfilledItem = "…"

var fileName = regexp.MustCompile(`^(\d{4})-[a-z0-9]+(-[a-z0-9]+)*\.md$`)

var templateTop = regexp.MustCompile(`^\s*# \{`)

var titleLine = regexp.MustCompile(`^\s*# \S`)

var chosen = regexp.MustCompile(`Chosen option: "(.+?)", because \S`)

var placeholder = regexp.MustCompile(`\{[^{}]*\}`)

var adrNumber = regexp.MustCompile(`\bADR[- ](\d{4})\b`)

// record is one file in the decisions directory that is named like a record.
type record struct {
	path string
	// source is the file's text without HTML comments, and text is source
	// without code. Every rule except the source references reads text.
	source, text string
}

// checkLocation reports each Markdown file outside dir that is a filled-in
// record, by its sections and title. Tracked and new files are read, so that
// a draft is judged before it is committed; a file whose title is still a
// placeholder is a template.
func checkLocation(ctx context.Context, repo *checksapi.Repo, dir string) error {
	listed, err := repo.UnignoredFiles(ctx)
	if err != nil {
		return err
	}
	for _, p := range slices.Sorted(slices.Values(listed)) {
		if !strings.HasSuffix(p, ".md") || strings.HasPrefix(p, dir+"/") {
			continue
		}
		data, err := fs.ReadFile(repo.FS, p)
		// A file git still lists may have been deleted from the checkout.
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		text := prose(withoutComments(string(data)))
		_, hasOptions := sectionOf(text, headingOptions)
		_, hasOutcome := sectionOf(text, headingOutcome)
		if hasOptions && hasOutcome && !templateTop.MatchString(text) {
			repo.Fail(p, "a decision record belongs in "+dir)
		}
	}
	return nil
}

// checkNumbering reports each number below the highest that no record uses.
func checkNumbering(repo *checksapi.Repo, dir string, numbers map[string]string) {
	highest := 0
	for number := range numbers {
		n, _ := strconv.Atoi(number)
		highest = max(highest, n)
	}
	for n := 1; n < highest; n++ {
		if padded := fmt.Sprintf("%04d", n); numbers[padded] == "" {
			repo.Fail(dir, fmt.Sprintf("number %s is missing", padded))
		}
	}
}

// checkSourceReferences reports each source file or src/ path the record
// names, which moves on while the record does not. Code blocks, inline code
// and link targets are searched; in the rest of the text a bare name that
// ends in .js, such as Node.js, is a technology.
func checkSourceReferences(repo *checksapi.Repo, r record) {
	for _, reference := range sourceReferences(r.source) {
		repo.Fail(r.path, "refers to source code: "+reference)
	}
}

// sourceReferences returns the distinct references to source code in text, in
// order of appearance: the source files and src/ paths that markers (code
// blocks, inline code and link targets) hold, then those in the rest of the
// text, except a bare Node.js-style name there.
func sourceReferences(text string) []string {
	var found []string
	for _, part := range marked.FindAllString(text, -1) {
		found = append(found, referencesIn(part)...)
	}
	for _, reference := range referencesIn(marked.ReplaceAllString(text, " ")) {
		if !technologyName.MatchString(reference) {
			found = append(found, reference)
		}
	}
	var distinct []string
	for _, reference := range found {
		if !slices.Contains(distinct, reference) {
			distinct = append(distinct, reference)
		}
	}
	return distinct
}

// technologyName is a bare file name that a technology is called by as often
// as a file, such as Node.js.
var technologyName = regexp.MustCompile(`^[\w-]+\.js$`)

// checkSections reports a record without a title, or whose sections are
// missing or out of order. A section is a whole line, ignoring trailing
// whitespace.
func checkSections(repo *checksapi.Repo, r record) {
	if !titleLine.MatchString(r.text) {
		repo.Fail(r.path, "must start with a # title")
	}
	var lines []string
	for line := range strings.SplitSeq(r.text, "\n") {
		lines = append(lines, strings.TrimRightFunc(line, unicode.IsSpace))
	}
	previous, previousAt := "", -1
	for _, section := range sections {
		at := slices.Index(lines, section)
		switch {
		case at == -1:
			repo.Fail(r.path, "missing "+quote(section))
		case previous != "" && at < previousAt:
			repo.Fail(r.path, fmt.Sprintf("%s must come after %s", quote(section), quote(previous)))
		default:
			previous, previousAt = section, at
		}
	}
}

// sections are the sections every record has, in the order the template gives
// them.
var sections = []string{"## Context and Problem Statement", headingOptions, headingOutcome, headingProsCons}

// checkOutcome reports a decision outcome that does not say which considered
// option it chose and why, or that names an option that is not listed.
func checkOutcome(repo *checksapi.Repo, r record) {
	outcome, ok := sectionOf(r.text, headingOutcome)
	if !ok {
		return
	}
	match := chosen.FindStringSubmatch(collapsed(outcome))
	if match == nil {
		repo.Fail(r.path, `Decision Outcome must say Chosen option: "<option>", because <why>`)
		return
	}
	section, _ := sectionOf(r.text, headingOptions)
	if !slices.Contains(listItems(section), match[1]) {
		repo.Fail(r.path, fmt.Sprintf("chosen option %s is not one of the considered options", quote(match[1])))
	}
}

// checkPlaceholders reports the first "{…}" and a "…" list item that the
// template left unfilled.
func checkPlaceholders(repo *checksapi.Repo, r record) {
	if found := placeholder.FindString(r.text); found != "" {
		repo.Fail(r.path, "has an unfilled placeholder "+found)
	}
	if slices.ContainsFunc(listItems(r.text), func(item string) bool { return strings.HasPrefix(item, unfilledItem) }) {
		repo.Fail(r.path, `has an unfilled "…" list item`)
	}
}

// checkReferences reports each "ADR-NNNN" or "ADR NNNN" in prose that names a
// number no record has.
func checkReferences(repo *checksapi.Repo, r record, numbers map[string]string) {
	for _, m := range adrNumber.FindAllStringSubmatch(r.text, -1) {
		if _, ok := numbers[m[1]]; !ok {
			repo.Fail(r.path, fmt.Sprintf("refers to ADR %s, which does not exist", m[1]))
		}
	}
}

// quote returns text in double quotes, without escaping the quotes inside
// it: option titles hold quotes, and a finding shows them as written.
func quote(text string) string {
	return fmt.Sprintf(`"%s"`, text)
}
