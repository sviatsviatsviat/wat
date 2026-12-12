package classfile

import (
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/mover"
	"github.com/sviatsviatsviat/wat/tools/lint/internal/receiver"
)

// Detect returns one package's findings in source order, skipping generated
// files. An external test package is passed on its own.
func Detect(fset *token.FileSet, files []*ast.File) []Finding {
	idx := newIndex(fset, files)
	var out []Finding
	for _, c := range idx.classes {
		misplaced := misplacedClass(c)
		out = append(out, misplaced...)
		var whole []mover.Move
		if len(misplaced) > 0 {
			whole = misplaced[0].Moves
		}
		out = append(out, strayMethods(c, whole)...)
	}
	out = append(out, foreignTypes(idx)...)
	slices.SortStableFunc(out, func(a, b Finding) int { return int(a.Pos - b.Pos) })
	return out
}

func wantFile(c *class) string {
	return fileName(c.spec.Name.Name, c.src.test)
}

func misplacedClass(c *class) []Finding {
	want := wantFile(c)
	if c.src.base == want {
		return nil
	}
	moves := []mover.Move{typeMove(&c.typeDecl, want)}
	for _, m := range c.methods {
		if sameKind(c, m) && m.src.base != want {
			moves = append(moves, funcMove(m, want))
		}
	}
	return []Finding{{
		Pos:     c.spec.Name.Pos(),
		Message: fmt.Sprintf("class %s belongs in %s, not %s", c.spec.Name.Name, want, c.src.base),
		Moves:   moves,
	}}
}

func strayMethods(c *class, whole []mover.Move) []Finding {
	want := wantFile(c)
	var out []Finding
	for _, m := range c.methods {
		if !sameKind(c, m) || m.src == c.src || m.src.base == want {
			continue
		}
		moves := whole
		if moves == nil {
			moves = []mover.Move{funcMove(m, want)}
		}
		out = append(out, Finding{
			Pos:     m.decl.Name.Pos(),
			Message: fmt.Sprintf("method %s.%s belongs in %s with its class", c.spec.Name.Name, m.decl.Name.Name, want),
			Moves:   moves,
		})
	}
	return out
}

func sameKind(c *class, m *methodDecl) bool {
	return c.src.test == m.src.test
}

func foreignTypes(idx *pkgIndex) []Finding {
	owners := map[*source]*class{}
	for _, c := range idx.classes {
		if c.src.base == wantFile(c) {
			owners[c.src] = c
		}
	}
	var out []Finding
	for _, t := range idx.types {
		owner := owners[t.src]
		if owner == nil || isClass(idx, t) || fileName(t.spec.Name.Name, t.src.test) == t.src.base {
			continue
		}
		want := fileName(t.spec.Name.Name, t.src.test)
		out = append(out, Finding{
			Pos: t.spec.Name.Pos(),
			Message: fmt.Sprintf("%s holds class %s, so type %s belongs in its own file %s",
				t.src.base, owner.spec.Name.Name, t.spec.Name.Name, want),
			Moves: []mover.Move{typeMove(t, want)},
		})
	}
	return out
}

func isClass(idx *pkgIndex, t *typeDecl) bool {
	return slices.ContainsFunc(idx.classes, func(c *class) bool { return c.spec == t.spec })
}

func typeMove(t *typeDecl, target string) mover.Move {
	return mover.Move{File: t.src.file, Gen: t.gen, Spec: t.spec, Target: target}
}

func funcMove(m *methodDecl, target string) mover.Move {
	return mover.Move{File: m.src.file, Func: m.decl, Target: target}
}

type source struct {
	file *ast.File
	base string
	test bool
}

type typeDecl struct {
	spec     *ast.TypeSpec
	gen      *ast.GenDecl
	src      *source
	isStruct bool
}

type methodDecl struct {
	decl *ast.FuncDecl
	src  *source
}

type class struct {
	typeDecl
	methods []*methodDecl
}

const testSuffix = "_test.go"

func fileName(name string, test bool) string {
	if test {
		return strings.ToLower(name) + testSuffix
	}
	return strings.ToLower(name) + ".go"
}

func newIndex(fset *token.FileSet, files []*ast.File) *pkgIndex {
	idx := &pkgIndex{}
	methods := map[string][]*methodDecl{}
	for _, f := range files {
		if ast.IsGenerated(f) {
			continue
		}
		base := filepath.Base(fset.PositionFor(f.Package, false).Filename)
		src := &source{file: f, base: base, test: strings.HasSuffix(base, testSuffix)}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.GenDecl:
				idx.addTypes(d, src)
			case *ast.FuncDecl:
				if name := receiver.TypeName(d); name != "" {
					methods[name] = append(methods[name], &methodDecl{decl: d, src: src})
				}
			}
		}
	}
	for _, t := range idx.types {
		if ms := methods[t.spec.Name.Name]; t.isStruct && len(ms) > 0 {
			idx.classes = append(idx.classes, &class{typeDecl: *t, methods: ms})
		}
	}
	return idx
}
