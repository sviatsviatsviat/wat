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

func checkRecords(ctx context.Context, repo *checksapi.Repo, s recordsSettings) error {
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

func prose(markdown string) string {
	return codeSpan.ReplaceAllString(markdown, "")
}

var codeSpan = regexp.MustCompile("(?s)```.*?```|`[^`\\n]*`")

var htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)

var spaces = regexp.MustCompile(`\s+`)

var listItem = regexp.MustCompile(`(?m)^[*-] (.*(?:\n[ \t]+\S.*)*)`)

var marked = regexp.MustCompile("(?s)```.*?```|`[^`\\n]*`|\\]\\([^)]*\\)")

func withoutComments(markdown string) string {
	return htmlComment.ReplaceAllString(markdown, "")
}

func collapsed(text string) string {
	return strings.TrimSpace(spaces.ReplaceAllString(text, " "))
}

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

const unfilledItem = "…"

var fileName = regexp.MustCompile(`^(\d{4})-[a-z0-9]+(-[a-z0-9]+)*\.md$`)

var templateTop = regexp.MustCompile(`^\s*# \{`)

var titleLine = regexp.MustCompile(`^\s*# \S`)

var chosen = regexp.MustCompile(`Chosen option: "(.+?)", because \S`)

var placeholder = regexp.MustCompile(`\{[^{}]*\}`)

var adrNumber = regexp.MustCompile(`\bADR[- ](\d{4})\b`)

type record struct {
	path         string
	source, text string
}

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

func checkSourceReferences(repo *checksapi.Repo, r record) {
	for _, reference := range sourceReferences(r.source) {
		repo.Fail(r.path, "refers to source code: "+reference)
	}
}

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

var technologyName = regexp.MustCompile(`^[\w-]+\.js$`)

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

var sections = []string{"## Context and Problem Statement", headingOptions, headingOutcome, headingProsCons}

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

func checkPlaceholders(repo *checksapi.Repo, r record) {
	if found := placeholder.FindString(r.text); found != "" {
		repo.Fail(r.path, "has an unfilled placeholder "+found)
	}
	if slices.ContainsFunc(listItems(r.text), func(item string) bool { return strings.HasPrefix(item, unfilledItem) }) {
		repo.Fail(r.path, `has an unfilled "…" list item`)
	}
}

func checkReferences(repo *checksapi.Repo, r record, numbers map[string]string) {
	for _, m := range adrNumber.FindAllStringSubmatch(r.text, -1) {
		if _, ok := numbers[m[1]]; !ok {
			repo.Fail(r.path, fmt.Sprintf("refers to ADR %s, which does not exist", m[1]))
		}
	}
}

func quote(text string) string {
	return fmt.Sprintf(`"%s"`, text)
}
