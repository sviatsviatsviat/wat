// Package modplugin registers an analyzer of this module as a golangci-lint
// module plugin.
package modplugin

import (
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

// Register makes analyzer a golangci-lint plugin under its name, without
// settings. loadMode is a register.LoadMode value.
func Register(analyzer *analysis.Analyzer, loadMode string) {
	register.Plugin(analyzer.Name, func(any) (register.LinterPlugin, error) {
		return plugin{analyzer: analyzer, loadMode: loadMode}, nil
	})
}
