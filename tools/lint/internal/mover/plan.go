package mover

import (
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
)

// Plan collects the moves of one fix pass, over every directory, until they are
// applied together.
type Plan struct {
	candidates []candidate
	pending    []pending
	targets    map[string]string
	removals   map[string][]span
	chunks     map[string][]chunk
	files      map[string]*parsedFile
	notes      []string
}

// NewPlan returns an empty plan.
func NewPlan() *Plan {
	return &Plan{
		targets:  map[string]string{},
		removals: map[string][]span{},
		chunks:   map[string][]chunk{},
		files:    map[string]*parsedFile{},
	}
}

// Offer adds to the plan the moves in d that resolve the finding at pos. They
// are made together or not at all: they are refused, with a note, when any of
// them would change a file that must not change or put a declaration in a file
// of another package.
func (p *Plan) Offer(d *Dir, pos token.Pos, moves []Move) {
	if reason := fileProblem(d, moves); reason != "" {
		p.note(d, pos, reason)
		return
	}
	p.candidates = append(p.candidates, candidate{dir: d, pos: pos, moves: moves})
}

// Apply makes the offered moves. changed reports whether there were any, and
// notes why some were left for a manual change. A failure while computing the
// new files leaves the tree as it was.
func (p *Plan) Apply() (notes []string, changed bool, err error) {
	p.finalize()
	if len(p.pending) == 0 {
		return p.notes, false, nil
	}
	resolve(p)
	return p.notes, true, apply(p)
}

// fileProblem says why the moves cannot be made because of the files they
// touch, or returns "".
func fileProblem(d *Dir, moves []Move) string {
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
func (p *Plan) finalize() {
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
func (p *Plan) refuseIf(reason func(candidate) string) {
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

// emptiedGroups refuses the moves out of a declaration group with a doc comment that
// they would leave empty, which would lose the comment.
func emptiedGroups(candidates []candidate) func(candidate) string {
	moved := map[*ast.GenDecl]map[ast.Spec]bool{}
	for _, c := range candidates {
		for _, m := range c.moves {
			if m.Spec == nil {
				continue
			}
			if moved[m.Gen] == nil {
				moved[m.Gen] = map[ast.Spec]bool{}
			}
			moved[m.Gen][m.Spec] = true
		}
	}
	return func(c candidate) string {
		for _, m := range c.moves {
			if m.Spec != nil && len(m.Gen.Specs) > 1 && m.Gen.Doc != nil && len(moved[m.Gen]) == len(m.Gen.Specs) {
				return "the declaration group has a doc comment and would be emptied; move its declarations by hand"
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

func moveNode(m Move) ast.Node {
	switch {
	case m.Func != nil:
		return m.Func
	case m.Spec != nil:
		return m.Spec
	}
	return m.Gen
}

func (p *Plan) note(d *Dir, pos token.Pos, reason string) {
	p.notes = append(p.notes, fmt.Sprintf("%s: %s", d.Position(pos), reason))
}

// text is the source between two positions of the pending move's source file,
// from the doc comment when there is one.
func (p *Plan) text(pd pending, doc *ast.CommentGroup, from, to token.Pos) string {
	a, b := pd.dir.fset.Position(start(doc, from)).Offset, pd.dir.fset.Position(to).Offset
	return string(pd.src.src[a:b])
}

// cut records the span of a declaration, doc comment included, to delete from
// its source file.
func (p *Plan) cut(pd pending, doc *ast.CommentGroup, from, to token.Pos) {
	a, b := pd.dir.fset.Position(start(doc, from)).Offset, pd.dir.fset.Position(to).Offset
	p.removals[pd.src.path] = append(p.removals[pd.src.path], span{a, b})
	p.files[pd.src.path] = pd.src
}

// paste records declaration text for the target file, with the imports of the
// source it comes from.
func (p *Plan) paste(pd pending, text string) {
	p.chunks[pd.target] = append(p.chunks[pd.target], chunk{text: text, imports: pd.src.file.Imports})
	if existing := pd.dir.byName[filepath.Base(pd.target)]; existing != nil {
		p.files[pd.target] = existing
	}
}

// start is the position a declaration's text begins at, doc comment included.
func start(doc *ast.CommentGroup, pos token.Pos) token.Pos {
	if doc != nil {
		return doc.Pos()
	}
	return pos
}
