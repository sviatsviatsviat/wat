package classfile

import (
	"go/ast"
	"go/token"
)

// pkgIndex is the declarations of the files of one package.
type pkgIndex struct {
	types   []*typeDecl
	classes []*class
}

func (idx *pkgIndex) addTypes(d *ast.GenDecl, src *source) {
	if d.Tok != token.TYPE {
		return
	}
	for _, s := range d.Specs {
		spec := s.(*ast.TypeSpec)
		_, isStruct := spec.Type.(*ast.StructType)
		idx.types = append(idx.types, &typeDecl{
			spec:     spec,
			gen:      d,
			src:      src,
			isStruct: isStruct && !spec.Assign.IsValid(),
		})
	}
}
