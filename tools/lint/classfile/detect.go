package classfile

import (
	"fmt"
	"go/ast"
	"go/token"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/mover"
)

// Detect returns the findings of the files of one package, in source order.
// Pass the files of a package as the compiler sees them: its non-test files
// and its in-package test files together, or the files of an external test
// package on their own. Generated files are ignored.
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

// wantFile is the file a class belongs in.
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

// strayMethods reports the methods of c away from the file the class belongs
// in. When the class is misplaced too, whole is the move of the class with all
// its methods, which resolves each finding at once; otherwise a finding moves
// its method alone.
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

// sameKind reports whether the method must sit in the file of the class. A
// method of a non-test class may be in a test file, as export_test.go does.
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

// source is a parsed file with the facts the rules need about it.
type source struct {
	file *ast.File
	base string
	test bool
}

// typeDecl is a package-level type.
type typeDecl struct {
	spec     *ast.TypeSpec
	gen      *ast.GenDecl
	src      *source
	isStruct bool
}

// methodDecl is a method, whatever its receiver names.
type methodDecl struct {
	decl *ast.FuncDecl
	src  *source
}

// class is a struct type with at least one method.
type class struct {
	typeDecl
	methods []*methodDecl
}

const testSuffix = "_test.go"

// fileName is the file that holds the class or type called name.
func fileName(name string, test bool) string {
	if test {
		return strings.ToLower(name) + testSuffix
	}
	return strings.ToLower(name) + ".go"
}
