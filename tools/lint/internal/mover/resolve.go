package mover

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"
)

// resolve turns the pending moves into the spans to cut and the text to add.
func resolve(p *Plan) {
	groups := map[*ast.GenDecl][]pending{}
	for _, pd := range p.pending {
		if g := pd.move.Gen; pd.move.Spec != nil && len(g.Specs) > 1 {
			groups[g] = append(groups[g], pd)
		}
	}
	for _, pd := range p.pending {
		m := pd.move
		switch {
		case m.Func != nil:
			end := trailing(pd, m.Func.End())
			p.cut(pd, m.Func.Doc, m.Func.Pos(), end)
			p.paste(pd, p.text(pd, m.Func.Doc, m.Func.Pos(), end))
		case m.Spec == nil || len(m.Gen.Specs) == 1:
			end := trailing(pd, m.Gen.End())
			p.cut(pd, m.Gen.Doc, m.Gen.Pos(), end)
			p.paste(pd, p.text(pd, m.Gen.Doc, m.Gen.Pos(), end))
		case groups[m.Gen] != nil:
			resolveGroup(p, m.Gen, groups[m.Gen])
			delete(groups, m.Gen)
		}
	}
}

// resolveGroup moves some of the specs of a "( ... )" group, each as a
// declaration of its own. Emptying a group that has a doc comment was refused
// when the plan was settled.
func resolveGroup(p *Plan, gen *ast.GenDecl, moved []pending) {
	whole := len(moved) == len(gen.Specs)
	for i, pd := range moved {
		spec := pd.move.Spec
		doc := specDoc(spec)
		end := trailing(pd, spec.End())
		if whole {
			if i == 0 {
				p.cut(pd, nil, gen.Pos(), gen.End())
			}
		} else {
			p.cut(pd, doc, spec.Pos(), end)
		}
		var decl strings.Builder
		if doc != nil {
			fmt.Fprintf(&decl, "%s\n", p.text(pd, nil, doc.Pos(), doc.End()))
		}
		fmt.Fprintf(&decl, "%s %s", gen.Tok.String(), p.text(pd, nil, spec.Pos(), end))
		p.paste(pd, decl.String())
	}
}

// specDoc is the doc comment of a type, const or var spec.
func specDoc(spec ast.Spec) *ast.CommentGroup {
	switch spec := spec.(type) {
	case *ast.TypeSpec:
		return spec.Doc
	case *ast.ValueSpec:
		return spec.Doc
	}
	return nil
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
