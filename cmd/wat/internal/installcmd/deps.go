package installcmd

import (
	"io"
	"os"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Deps holds the injectable dependencies of Cmd.
type Deps struct {
	// Agents are the agents that --agent selects from.
	Agents *common.Registry
	// Project holds the hooks to install.
	Project shared.Project
	// Stderr receives errors.
	Stderr    io.Writer
	Stat      func(string) (os.FileInfo, error)
	ReadFile  func(string) ([]byte, error)
	MkdirAll  func(string, os.FileMode) error
	WriteFile func(string, []byte, os.FileMode) error
	LookPath  func(string) (string, error)
}
