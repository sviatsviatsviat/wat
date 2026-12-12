package modplugin

import "golang.org/x/tools/go/analysis"

type plugin struct {
	analyzer *analysis.Analyzer
	loadMode string
}

func (p plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{p.analyzer}, nil
}

func (p plugin) GetLoadMode() string {
	return p.loadMode
}
