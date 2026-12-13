package commentchurn

import (
	"bytes"
	"cmp"
	"fmt"
	"go/doc/comment"
	"go/parser"
	"go/token"
	"path"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/prose"
)

const advice = "likely a defect: a comment that goes stale while its code does not change describes implementation, not the contract. " +
	"Revert it if the old wording is still true; otherwise state only the contract and report what made the old wording wrong"

// Find returns the comment changes of changes, by path and line, with the
// package overviews last. A file that does not parse is an error.
func Find(changes []Change) ([]Finding, error) {
	var findings []Finding
	var overviews []string
	before, after := map[string]declaration{}, map[string]declaration{}
	for _, change := range changes {
		was := map[string]declaration{}
		old, err := read(change.Path, change.Old, was)
		if err != nil {
			return nil, err
		}
		kept := map[string]declaration{}
		current, err := read(change.Path, change.New, kept)
		if err != nil {
			return nil, err
		}
		commentsOnly := change.Old != nil && change.New != nil && old.code == current.code && old.prose != current.prose
		if current.overview != old.overview {
			findings = append(findings, oversized(change.Path, current)...)
		}
		switch {
		case !commentsOnly:
			// A comments-only file is reported whole, so neither side of it
			// is compared by declaration.
			add(before, was)
			add(after, kept)
		case path.Base(change.Path) == "doc.go":
			overviews = append(overviews, change.Path)
		default:
			findings = append(findings, Finding{Path: change.Path, Line: firstChange(change.Old, change.New),
				Message: "only comments changed; " + advice})
		}
	}
	for key, now := range after {
		if was, ok := before[key]; ok && was.code == now.code && was.prose != now.prose {
			findings = append(findings, Finding{Path: now.path, Line: now.line,
				Message: fmt.Sprintf("comment of %s changed, its code did not; %s", now.name, advice)})
		}
	}
	slices.SortFunc(findings, func(a, b Finding) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line))
	})
	if len(overviews) > 0 {
		findings = append(findings, Finding{
			Message: fmt.Sprintf("only package overviews changed: %s; %s", strings.Join(overviews, ", "), advice),
		})
	}
	return findings, nil
}

func firstChange(old, updated []byte) int {
	// GitHub shows a warning beside the diff only on a line that is in it.
	was, now := slices.Collect(bytes.Lines(old)), slices.Collect(bytes.Lines(updated))
	for i, line := range now {
		if i >= len(was) || !bytes.Equal(was[i], line) {
			return i + 1
		}
	}
	return len(now)
}

func add(into, from map[string]declaration) {
	for key, d := range from {
		into[key] = into[key].join(d)
	}
}

func read(name string, src []byte, decls map[string]declaration) (source, error) {
	if src == nil {
		return source{}, nil
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, name, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return source{}, err
	}
	s := splitter{fset: fset, src: src, file: file}
	for _, node := range declared(file) {
		code, prose := s.split(node.from, node.to)
		key := fmt.Sprintf("%s %s %s", path.Dir(name), file.Name.Name, node.name)
		decls[key] = decls[key].join(declaration{
			name: node.name, path: name, line: fset.Position(node.from).Line, code: code, prose: prose,
		})
	}
	code, prose := s.split(file.FileStart, file.FileEnd)
	whole := source{code: code, prose: prose}
	if file.Doc != nil {
		whole.overview, whole.line = file.Doc.Text(), fset.Position(file.Doc.Pos()).Line
	}
	return whole, nil
}

type source struct {
	code, prose, overview string
	line                  int
}

func oversized(path string, overview source) []Finding {
	var parser comment.Parser
	titles := []string{"opening"}
	sections := [][]comment.Block{nil}
	for _, block := range parser.Parse(overview.overview).Content {
		if heading, ok := block.(*comment.Heading); ok {
			titles = append(titles, fmt.Sprintf("%q", headingText(heading)))
			sections = append(sections, nil)
			continue
		}
		sections[len(sections)-1] = append(sections[len(sections)-1], block)
	}
	var findings []Finding
	for i, section := range sections {
		if n := prose.Words(section); n > maxSectionWords {
			findings = append(findings, Finding{Path: path, Line: overview.line, Message: fmt.Sprintf(
				"%s section of the package overview has %d words of prose, more than %d; cut it", titles[i], n, maxSectionWords)})
		}
	}
	return findings
}

const maxSectionWords = 60

func headingText(heading *comment.Heading) string {
	var text strings.Builder
	for _, part := range heading.Text {
		if plain, ok := part.(comment.Plain); ok {
			text.WriteString(string(plain))
		}
	}
	return text.String()
}
