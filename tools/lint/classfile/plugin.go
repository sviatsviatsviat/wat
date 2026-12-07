package classfile

import (
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

// The custom golangci-lint binary imports this package for its init alone, so
// registering here is how the linter becomes known to it.
func init() {
	register.Plugin("classfile", New)
}

// New builds the golangci-lint plugin of Analyzer. The linter has no
// settings, so conf is ignored.
func New(any) (register.LinterPlugin, error) {
	return plugin{}, nil
}

type plugin struct{}

// BuildAnalyzers returns Analyzer.
func (plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{Analyzer}, nil
}

// GetLoadMode asks golangci-lint for syntax only.
func (plugin) GetLoadMode() string {
	return register.LoadModeSyntax
}
