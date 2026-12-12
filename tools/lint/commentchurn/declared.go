package commentchurn

import (
	"fmt"
	"go/ast"
	"go/token"
)

func declared(file *ast.File) []span {
	spans := []span{spanOf("package", file.Doc, file.Package, file.Name.End())}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			name := d.Name.Name
			if d.Recv != nil {
				name = fmt.Sprintf("%s.%s", receiver(d.Recv.List[0].Type), d.Name.Name)
			}
			spans = append(spans, spanOf(name, d.Doc, d.Pos(), d.End()))
		case *ast.GenDecl:
			spans = append(spans, specSpans(d)...)
		}
	}
	return spans
}

func receiver(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return receiver(e.X)
	case *ast.IndexExpr:
		return receiver(e.X)
	case *ast.IndexListExpr:
		return receiver(e.X)
	}
	return ""
}

func specSpans(d *ast.GenDecl) []span {
	var spans []span
	for i, spec := range d.Specs {
		var name string
		var doc, trailing *ast.CommentGroup
		switch s := spec.(type) {
		case *ast.TypeSpec:
			name, doc, trailing = s.Name.Name, s.Doc, s.Comment
		case *ast.ValueSpec:
			name, doc, trailing = s.Names[0].Name, s.Doc, s.Comment
		default:
			continue
		}
		if i == 0 && d.Doc != nil {
			doc = d.Doc
		}
		end := spec.End()
		if trailing != nil {
			end = trailing.End()
		}
		spans = append(spans, spanOf(name, doc, spec.Pos(), end))
	}
	return spans
}

func spanOf(name string, doc *ast.CommentGroup, from, to token.Pos) span {
	if doc != nil {
		from = doc.Pos()
	}
	return span{name: name, from: from, to: to}
}

type span struct {
	name     string
	from, to token.Pos
}
