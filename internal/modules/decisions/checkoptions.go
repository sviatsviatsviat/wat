package decisions

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

var subheading = regexp.MustCompile(`(?m)^### `)

// checkOptions reports fewer than two considered options, an option without
// its subsection under the pros and cons or without a good and a bad argument,
// and a subsection for something that is not an option.
func checkOptions(repo *checksapi.Repo, r record) {
	section, ok := sectionOf(r.text, headingOptions)
	if !ok {
		return
	}
	// A leftover "…" item is reported as unfilled, not counted as an option.
	options := slices.DeleteFunc(listItems(section), func(item string) bool { return strings.HasPrefix(item, unfilledItem) })
	if len(slices.Compact(slices.Sorted(slices.Values(options)))) < 2 {
		repo.Fail(r.path, "must consider at least two options")
	}
	argued, ok := sectionOf(r.text, headingProsCons)
	if !ok {
		return
	}
	parts := subsectionsOf(argued)
	for _, option := range options {
		i := slices.IndexFunc(parts, func(p subsection) bool { return p.title == option })
		if i == -1 {
			repo.Fail(r.path, fmt.Sprintf("missing %s under %s", quote("### "+option), quote(headingProsCons)))
			continue
		}
		items := listItems(parts[i].body)
		for _, side := range []string{"Good", "Bad"} {
			if !slices.ContainsFunc(items, func(item string) bool { return strings.HasPrefix(item, side+", because ") }) {
				repo.Fail(r.path, fmt.Sprintf("option %s needs a %s argument", quote(option), quote(side+", because")))
			}
		}
	}
	for _, part := range parts {
		if !slices.Contains(options, part.title) {
			repo.Fail(r.path, quote("### "+part.title)+" is not one of the considered options")
		}
	}
}

// subsection is the text under one "### " heading.
type subsection struct {
	title string
	body  string
}

// subsectionsOf returns the "### " subsections of section in order. A title
// that repeats keeps the position of its first heading and the body of its
// last.
func subsectionsOf(section string) []subsection {
	var parts []subsection
	for _, part := range subheading.Split(section, -1)[1:] {
		title, body, _ := strings.Cut(part, "\n")
		title = strings.TrimSpace(title)
		found := false
		for i := range parts {
			if parts[i].title == title {
				parts[i].body = body
				found = true
			}
		}
		if !found {
			parts = append(parts, subsection{title: title, body: body})
		}
	}
	return parts
}
