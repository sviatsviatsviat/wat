package noconcat

import (
	"github.com/golangci/plugin-module-register/register"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/modplugin"
)

// The custom golangci-lint binary imports this package for its init alone, so
// registering here is how the linter becomes known to it.
func init() {
	modplugin.Register(Analyzer, register.LoadModeTypesInfo)
}
