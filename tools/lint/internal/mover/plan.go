package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/tools/lint/classfile"
)

// plan collects the moves of one fix pass, over every directory, until they
// are applied together.
type plan struct {
	candidates []candidate
	pending    []pending
	targets    map[string]string
	removals   map[string][]span
	chunks     map[string][]chunk
	files      map[string]*parsedFile
	notes      []string
}

func newPlan() *plan {
	return &plan{
		targets:  map[string]string{},
		removals: map[string][]span{},
		chunks:   map[string][]chunk{},
		files:    map[string]*parsedFile{},
	}
}

// collect offers the findings of a directory to the plan. A finding is refused,
// with a note, when any of its moves would change a file that must not change
// or put a declaration in a file of another package.
func (p *plan) collect(d *pkgDir, findings []classfile.Finding) {
	for _, f := range findings {
		if reason := fileProblem(d, f.Moves); reason != "" {
			p.note(d, f.Pos, reason)
			continue
		}
		p.candidates = append(p.candidates, candidate{dir: d, pos: f.Pos, moves: f.Moves})
	}
}

// fileProblem says why the moves cannot be made because of the files they
// touch, or returns "".
func fileProblem(d *pkgDir, moves []classfile.Move) string {
	for _, m := range moves {
		src := d.byAST[m.File]
		if src.constrained {
			return fmt.Sprintf("%s has a build constraint; move it by hand", src.path)
		}
		existing := d.byName[m.Target]
		if existing == nil {
			continue
		}
		if existing.constrained {
			return fmt.Sprintf("%s has a build constraint; move it by hand", existing.path)
		}
		if existing.file.Name.Name != m.File.Name.Name {
			return fmt.Sprintf("%s belongs to package %s, not %s", existing.path, existing.file.Name.Name, m.File.Name.Name)
		}
	}
	return ""
}

// finalize settles which candidates go ahead once every directory has been
// offered, and lists their moves, each declaration once.
func (p *plan) finalize() {
	p.refuseIf(emptiedGroups(p.candidates))
	p.refuseIf(packageClashes())
	seen := map[ast.Node]bool{}
	for _, c := range p.candidates {
		for _, m := range c.moves {
			node := moveNode(m)
			src := c.dir.byAST[m.File]
			target := filepath.Join(c.dir.path, m.Target)
			if seen[node] || src.path == target {
				continue
			}
			seen[node] = true
			p.targets[target] = m.File.Name.Name
			p.pending = append(p.pending, pending{dir: c.dir, src: src, move: m, target: target})
		}
	}
}

// refuseIf drops the candidates for which reason returns a text, with a note.
func (p *plan) refuseIf(reason func(candidate) string) {
	kept := p.candidates[:0]
	for _, c := range p.candidates {
		if r := reason(c); r != "" {
			p.note(c.dir, c.pos, r)
			continue
		}
		kept = append(kept, c)
	}
	p.candidates = kept
}

// emptiedGroups refuses the moves out of a type group with a doc comment that
// they would leave empty, which would lose the comment.
func emptiedGroups(candidates []candidate) func(candidate) string {
	moved := map[*ast.GenDecl]map[*ast.TypeSpec]bool{}
	for _, c := range candidates {
		for _, m := range c.moves {
			if m.Spec == nil {
				continue
			}
			if moved[m.Gen] == nil {
				moved[m.Gen] = map[*ast.TypeSpec]bool{}
			}
			moved[m.Gen][m.Spec] = true
		}
	}
	return func(c candidate) string {
		for _, m := range c.moves {
			if m.Spec != nil && len(m.Gen.Specs) > 1 && m.Gen.Doc != nil && len(moved[m.Gen]) == len(m.Gen.Specs) {
				return "the type group has a doc comment and would be emptied; move its types by hand"
			}
		}
		return ""
	}
}

// packageClashes refuses a candidate that would put declarations of two
// packages in one new file, such as a package and its external test package.
func packageClashes() func(candidate) string {
	targets := map[string]string{}
	return func(c candidate) string {
		for _, m := range c.moves {
			target := filepath.Join(c.dir.path, m.Target)
			if other, ok := targets[target]; ok && other != m.File.Name.Name {
				return fmt.Sprintf("%s would hold declarations of packages %s and %s", target, other, m.File.Name.Name)
			}
		}
		for _, m := range c.moves {
			targets[filepath.Join(c.dir.path, m.Target)] = m.File.Name.Name
		}
		return ""
	}
}

func moveNode(m classfile.Move) ast.Node {
	if m.Spec != nil {
		return m.Spec
	}
	return m.Func
}

func (p *plan) note(d *pkgDir, pos token.Pos, reason string) {
	p.notes = append(p.notes, fmt.Sprintf("%s: %s", position(d.fset, pos), reason))
}

// trailing is the end of a declaration extended over a comment that follows it
// on its last line.
func trailing(pd pending, end token.Pos) token.Pos {
	line := pd.dir.fset.Position(end).Line
	for _, cg := range pd.src.file.Comments {
		if cg.Pos() >= end && pd.dir.fset.Position(cg.Pos()).Line == line {
			return cg.End()
		}
	}
	return end
}

// text is the source between two positions of the pending move's source file,
// from the doc comment when there is one.
func (p *plan) text(pd pending, doc *ast.CommentGroup, from, to token.Pos) string {
	a, b := pd.dir.fset.Position(start(doc, from)).Offset, pd.dir.fset.Position(to).Offset
	return string(pd.src.src[a:b])
}

// cut records the span of a declaration, doc comment included, to delete from
// its source file.
func (p *plan) cut(pd pending, doc *ast.CommentGroup, from, to token.Pos) {
	a, b := pd.dir.fset.Position(start(doc, from)).Offset, pd.dir.fset.Position(to).Offset
	p.removals[pd.src.path] = append(p.removals[pd.src.path], span{a, b})
	p.files[pd.src.path] = pd.src
}

// paste records declaration text for the target file, with the imports of the
// source it comes from.
func (p *plan) paste(pd pending, text string) {
	p.chunks[pd.target] = append(p.chunks[pd.target], chunk{text: text, imports: pd.src.file.Imports})
	if existing := pd.dir.byName[filepath.Base(pd.target)]; existing != nil {
		p.files[pd.target] = existing
	}
}
