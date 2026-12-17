package composition

import "github.com/sviatsviatsviat/wat/internal/core/install"

type agentInstaller struct {
	agent   string
	install install.Installer
}
