package decisions

import (
	"context"
	"fmt"
	"io/fs"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// valid is a decision record that satisfies every rule of the check.
const valid = `# Store sessions in files

## Context and Problem Statement

Where do sessions live?

## Considered Options

- Files
- A "real" database,
  with a server

## Decision Outcome

Chosen option: "A "real" database, with a server", because
it is the only one that can be queried.

## Pros and Cons of the Options

### Files

- Good, because nothing has to run
- Bad, because they cannot be queried

### A "real" database, with a server

- Good, because it
  can be queried
- Neutral, because it is common
- Bad, because it has to run
`

// template is the MADR 4.0.0 minimal template with its pros and cons, as the
// adr skill copies it.
const template = `# {short title, representative of solved problem and found solution}

## Context and Problem Statement

{Describe the context and problem statement, e.g., in free form using two to three sentences or in the form of an illustrative story. You may want to articulate the problem in form of a question and add links to collaboration boards or issue management systems.}

## Considered Options

* {title of option 1}
* {title of option 2}
* … <!-- numbers of options can vary -->

## Decision Outcome

Chosen option: "{title of option 1}", because {justification. e.g., only option, which meets k.o. criterion decision driver | which resolves force {force} | … | comes out best (see below)}.

<!-- This is an optional element. Feel free to remove. -->
### Consequences

* Good, because {positive consequence, e.g., improvement of one or more desired qualities, …}
* Bad, because {negative consequence, e.g., compromising one or more desired qualities, …}
* … <!-- numbers of consequences can vary -->

## Pros and Cons of the Options

### {title of option 1}

* Good, because {argument}
<!-- "Neutral, because" is for an argument that weighs neither way -->
* Bad, because {argument}

### {title of option 2}

* Good, because {argument}
* Bad, because {argument}
`

const (
	decisionsDir = "docs/decisions"
	firstRecord  = "0001-a.md"
	secondRecord = "0002-b.md"
	badFileName  = "must be a file named NNNN-title-with-dashes.md"
	prosCons     = "## Pros and Cons of the Options"
)

// recordTree is a tree whose decision directory holds the records, by file
// name.
func recordTree(records map[string]string) fstest.MapFS {
	tree := fstest.MapFS{}
	for name, text := range records {
		tree[decisionsDir+"/"+name] = &fstest.MapFile{Data: []byte(text)}
	}
	return tree
}

// problems runs the records check with options opts on tree, as if git listed
// every file of the tree, and returns each finding as "where: message".
func problems(t *testing.T, tree fstest.MapFS, opts *recordsOptions) []string {
	t.Helper()
	repo := checksapi.NewRepo("/r", "decisions", "records")
	repo.FS = tree
	repo.Options = opts
	repo.UnignoredFiles = func(context.Context) ([]string, error) {
		var paths []string
		for name, file := range tree {
			if !file.Mode.IsDir() {
				paths = append(paths, name)
			}
		}
		return paths, nil
	}
	if err := checkRecords(context.Background(), repo); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range repo.Findings() {
		got = append(got, f.Where+": "+f.Message)
	}
	return got
}

// at is a finding in the file name of the decision directory.
func at(name, message string) string { return decisionsDir + "/" + name + ": " + message }

func recordProblems(t *testing.T, records map[string]string) []string {
	t.Helper()
	return problems(t, recordTree(records), newRecordsOptions().(*recordsOptions))
}

// replaceAll replaces each match of pattern in text with repl.
func replaceAll(text, pattern, repl string) string {
	return regexp.MustCompile(pattern).ReplaceAllLiteralString(text, repl)
}

func wantProblems(t *testing.T, got, want []string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("findings:\n%q\nwant:\n%q", got, want)
	}
}

func TestChecks(t *testing.T) {
	checks := Checks()
	if len(checks) != 1 || checks[0].Name != "records" || checks[0].Run == nil || checks[0].Options == nil {
		t.Fatalf("checks = %+v, want one check named records with options", checks)
	}
	if opts, ok := checks[0].Options().(*recordsOptions); !ok || opts.Dir != decisionsDir {
		t.Fatalf("default options = %+v, want dir %s", checks[0].Options(), decisionsDir)
	}
}

// fillTemplate fills in the template: it drops the "…" items, names the two
// options and replaces every other placeholder with text.
func fillTemplate(text string) string {
	text = replaceAll(text, `(?m)^\* … .*\n`, "")
	text = regexp.MustCompile(`\{title of option (\d)\}`).ReplaceAllString(text, "Option $1")
	return regexp.MustCompile(`\{(?:[^{}]|\{[^{}]*\})*\}`).ReplaceAllString(text, "text")
}

func TestCheckRecords_projectWithoutRecords(t *testing.T) {
	wantProblems(t, problems(t, fstest.MapFS{"README.md": {Data: []byte("# Readme\n")}}, newRecordsOptions().(*recordsOptions)), nil)
}

func TestCheckRecords_recordKeptElsewhere(t *testing.T) {
	tree := fstest.MapFS{
		"docs/adr/" + firstRecord: {Data: []byte(valid)},
		"NOTES.md":                {Data: []byte(valid)},
		"template.md":             {Data: []byte(template)},
		"README.md":               {Data: []byte("# Format\n\n```md\n" + valid + "```\n")},
		"plain.txt":               {Data: []byte(valid)},
		"commented.md":            {Data: []byte("# T\n\n<!--\n## Considered Options\n## Decision Outcome\n-->\n")},
	}
	want := []string{
		"NOTES.md: a decision record belongs in docs/decisions",
		"docs/adr/0001-a.md: a decision record belongs in docs/decisions",
	}
	wantProblems(t, problems(t, tree, newRecordsOptions().(*recordsOptions)), want)
}

func TestCheckRecords_listedFileDeleted(t *testing.T) {
	repo := checksapi.NewRepo("/r", "decisions", "records")
	repo.FS = fstest.MapFS{}
	repo.Options = newRecordsOptions()
	repo.UnignoredFiles = func(context.Context) ([]string, error) { return []string{"gone.md"}, nil }
	if err := checkRecords(context.Background(), repo); err != nil || repo.Findings() != nil {
		t.Fatalf("err = %v, findings = %v, want neither", err, repo.Findings())
	}
}

func TestCheckRecords_customDir(t *testing.T) {
	tree := fstest.MapFS{
		"docs/adr/0001-a.md":     {Data: []byte(valid)},
		"docs/adr/notes.md":      {Data: []byte("x")},
		"docs/decisions/0001.md": {Data: []byte(valid)},
	}
	want := []string{
		"docs/decisions/0001.md: a decision record belongs in docs/adr",
		"docs/adr/notes.md: " + badFileName,
	}
	wantProblems(t, problems(t, tree, &recordsOptions{Dir: "docs/adr/"}), want)
}

func TestCheckRecords_valid(t *testing.T) {
	tests := []struct {
		name    string
		records map[string]string
	}{
		{name: "records numbered from 0001, one referring to the other", records: map[string]string{
			"0001-store-sessions.md": valid,
			"0002-move-sessions.md":  valid + "\nSupersedes ADR-0001.\n",
		}},
		{name: "the template once it is filled in", records: map[string]string{"0001-filled.md": fillTemplate(template)}},
		{name: "technology names, data files, code examples and web pages", records: map[string]string{firstRecord: valid + `
We use Node.js and three.js with package.json, ` + "`await save()`" + ` and
[the docs](https://nodejs.org/api/modules.html). <!-- src/hidden.ts -->
`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantProblems(t, recordProblems(t, tt.records), nil)
		})
	}
}

func TestCheckRecords_unfilledTemplate(t *testing.T) {
	got := recordProblems(t, map[string]string{"0001-empty.md": template})
	for _, want := range []string{
		at("0001-empty.md", "has an unfilled placeholder {short title, representative of solved problem and found solution}"),
		at("0001-empty.md", `has an unfilled "…" list item`),
	} {
		if !slices.Contains(got, want) {
			t.Errorf("findings %q lack %q", got, want)
		}
	}
	for _, finding := range got {
		if strings.Contains(finding, `"### …"`) {
			t.Errorf("finding %q reports a template item as a subsection", finding)
		}
	}
}

func TestCheckRecords_names(t *testing.T) {
	tree := recordTree(map[string]string{firstRecord: valid, "0001-b.md": valid, "Sessions.md": valid})
	tree[decisionsDir+"/backend/.gitkeep"] = &fstest.MapFile{}
	tree[decisionsDir+"/0003-link.md"] = &fstest.MapFile{Data: []byte(firstRecord), Mode: fs.ModeSymlink}
	want := []string{
		at("0001-b.md", "number 0001 is already used by 0001-a.md"),
		at("0003-link.md", badFileName),
		at("Sessions.md", badFileName),
		at("backend", badFileName),
	}
	wantProblems(t, problems(t, tree, newRecordsOptions().(*recordsOptions)), want)
}

func TestCheckRecords_numbering(t *testing.T) {
	want := []string{"0001", "0003", "0004"}
	for i, number := range want {
		want[i] = decisionsDir + ": number " + number + " is missing"
	}
	wantProblems(t, recordProblems(t, map[string]string{"0002-a.md": valid, "0005-b.md": valid}), want)
}

func TestCheckRecords_titleAndSections(t *testing.T) {
	text := "## Considered Options\n\n- Files\n\n## Context and Problem Statement\n\nWhere?\n"
	want := []string{
		at(firstRecord, "must start with a # title"),
		at(firstRecord, `"## Considered Options" must come after "## Context and Problem Statement"`),
		at(firstRecord, `missing "## Decision Outcome"`),
		at(firstRecord, `missing "`+prosCons+`"`),
		at(firstRecord, "must consider at least two options"),
	}
	wantProblems(t, recordProblems(t, map[string]string{firstRecord: text}), want)
}

func TestCheckRecords_sectionLinesAreWhole(t *testing.T) {
	text := strings.Replace(valid, "## Decision Outcome", "## Decision Outcome and more", 1)
	wantProblems(t, recordProblems(t, map[string]string{firstRecord: text}), []string{at(firstRecord, `missing "## Decision Outcome"`)})
}

func TestCheckRecords_options(t *testing.T) {
	single := replaceAll(strings.Replace(valid, "- Files\n", "", 1), `(?s)### Files.*?### A`, "### A")
	twice := strings.Replace(single, `- A "real"`, "- A \"real\" database, with a server\n- A \"real\"", 1)
	unargued := strings.Replace(valid, "- Bad, because they cannot be queried\n", "", 1)
	unargued = strings.Replace(unargued, `### A "real" database, with a server`, "### Cloud", 1)
	unfilled := strings.Replace(valid, "- Files\n", "- Files\n- … more\n", 1)

	tests := []struct {
		name string
		text string
		want []string
	}{
		{name: "a single option", text: single, want: []string{"must consider at least two options"}},
		{name: "a single option listed twice", text: twice, want: []string{"must consider at least two options"}},
		{name: "an option without its argument, one without its subsection, a subsection for no option", text: unargued, want: []string{
			`option "Files" needs a "Bad, because" argument`,
			`missing "### A "real" database, with a server" under "` + prosCons + `"`,
			`"### Cloud" is not one of the considered options`,
		}},
		{name: "an unfilled item is not an option", text: unfilled, want: []string{`has an unfilled "…" list item`}},
		{name: "no good argument", text: strings.Replace(valid, "- Good, because nothing has to run\n", "", 1), want: []string{
			`option "Files" needs a "Good, because" argument`,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var want []string
			for _, message := range tt.want {
				want = append(want, at(firstRecord, message))
			}
			wantProblems(t, recordProblems(t, map[string]string{firstRecord: tt.text}), want)
		})
	}
}

func TestCheckRecords_outcome(t *testing.T) {
	want := []string{
		at(firstRecord, `chosen option "Cloud" is not one of the considered options`),
		at(secondRecord, `Decision Outcome must say Chosen option: "<option>", because <why>`),
	}
	records := map[string]string{
		firstRecord:  replaceAll(valid, `(?s)Chosen option: ".*", because`, `Chosen option: "Cloud", because`),
		secondRecord: replaceAll(valid, `(?s)Chosen option:.*?\n## Pros`, "We use files.\n\n## Pros"),
	}
	wantProblems(t, recordProblems(t, records), want)
}

func TestCheckRecords_adrReferences(t *testing.T) {
	text := valid + "\nSupersedes ADR 0009. `ADR-0008` is only an example.\n"
	wantProblems(t, recordProblems(t, map[string]string{firstRecord: text}), []string{at(firstRecord, "refers to ADR 0009, which does not exist")})
}

func TestCheckRecords_sourceReferences(t *testing.T) {
	text := valid + `
See [the store](../../app/store.ts), ` + "`checks/adr.mjs`" + `, main.py:42 and src/control/.

` + "```js" + `
import x from "./helpers.js";
` + "```" + `
`
	var want []string
	for _, reference := range []string{storeRef, "checks/adr.mjs", helpersRef, lineRef, srcDir + "control/"} {
		want = append(want, at(firstRecord, "refers to source code: "+reference))
	}
	wantProblems(t, recordProblems(t, map[string]string{firstRecord: text}), want)
}

func TestCheckRecords_errors(t *testing.T) {
	t.Run("options of another type", func(t *testing.T) {
		repo := checksapi.NewRepo("/r", "decisions", "records")
		for _, opts := range []any{nil, recordsOptions{}} {
			repo.Options = opts
			err := checkRecords(context.Background(), repo)
			if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("options are %T", opts)) {
				t.Errorf("options %T: err = %v, want the type named", opts, err)
			}
		}
	})
	t.Run("git cannot list the files", func(t *testing.T) {
		repo := checksapi.NewRepo("/r", "decisions", "records")
		repo.Options = newRecordsOptions()
		repo.UnignoredFiles = func(context.Context) ([]string, error) { return nil, fmt.Errorf("git failed") }
		if err := checkRecords(context.Background(), repo); err == nil || err.Error() != "git failed" {
			t.Fatalf("err = %v, want git failed", err)
		}
	})
	t.Run("the decision directory is a file", func(t *testing.T) {
		repo := checksapi.NewRepo("/r", "decisions", "records")
		repo.FS = fstest.MapFS{"docs": {Data: []byte("x")}}
		repo.Options = &recordsOptions{Dir: "docs"}
		repo.UnignoredFiles = func(context.Context) ([]string, error) { return nil, nil }
		if err := checkRecords(context.Background(), repo); err == nil {
			t.Fatal("err = nil, want the read error")
		}
	})
}
