package commentchurn

import (
	"cmp"
	"fmt"
	"go/parser"
	"go/token"
	"path"
	"slices"
	"strings"
)

const advice = "name what made the old wording wrong, or revert it"

// Find returns the comment changes of changes, by path and line, with the
// package overviews last. A file that does not parse is an error.
func Find(changes []Change) ([]Finding, error) {
	var findings []Finding
	var overviews []string
	before, after := map[string]declaration{}, map[string]declaration{}
	for _, change := range changes {
		old, err := read(change.Path, change.Old, before)
		if err != nil {
			return nil, err
		}
		kept := map[string]declaration{}
		current, err := read(change.Path, change.New, kept)
		if err != nil {
			return nil, err
		}
		commentsOnly := change.Old != nil && change.New != nil && old.code == current.code && old.prose != current.prose
		switch {
		case !commentsOnly:
			for key, d := range kept {
				after[key] = after[key].join(d)
			}
		case path.Base(change.Path) == "doc.go":
			overviews = append(overviews, change.Path)
		default:
			findings = append(findings, Finding{Path: change.Path, Line: 1, Message: "only comments changed; " + advice})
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
	return source{code: code, prose: prose}, nil
}

type source struct{ code, prose string }
