package modplugin

import "golang.org/x/tools/go/analysis"

type plugin struct {
	analyzer *analysis.Analyzer
	loadMode string
}

// BuildAnalyzers returns the registered analyzer.
func (p plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{p.analyzer}, nil
}

// GetLoadMode returns the registered load mode.
func (p plugin) GetLoadMode() string {
	return p.loadMode
}
