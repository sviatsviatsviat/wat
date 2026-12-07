package classfile

import (
	"go/ast"
	"go/token"
	"path/filepath"
	"strings"
)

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
				if name := receiverName(d); name != "" {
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

// receiverName is the type a method is declared on, or "" for a function.
func receiverName(d *ast.FuncDecl) string {
	if d.Recv == nil || len(d.Recv.List) != 1 {
		return ""
	}
	e := d.Recv.List[0].Type
	for {
		switch x := e.(type) {
		case *ast.StarExpr:
			e = x.X
		case *ast.ParenExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.IndexListExpr:
			e = x.X
		case *ast.Ident:
			return x.Name
		default:
			return ""
		}
	}
}
