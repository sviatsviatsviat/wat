// Package modplugin registers an analyzer of this module as a golangci-lint
// module plugin.
package modplugin

import (
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

// Register makes analyzer known to the custom golangci-lint binary under its
// name. loadMode is a register.LoadMode value: how much of a package
// golangci-lint loads for it. The linter has no settings.
func Register(analyzer *analysis.Analyzer, loadMode string) {
	register.Plugin(analyzer.Name, func(any) (register.LinterPlugin, error) {
		return plugin{analyzer: analyzer, loadMode: loadMode}, nil
	})
}
