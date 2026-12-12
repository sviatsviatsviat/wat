package noconcat

import (
	"github.com/golangci/plugin-module-register/register"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/modplugin"
)

func init() {
	modplugin.Register(Analyzer, register.LoadModeTypesInfo)
}
