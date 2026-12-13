package doctorcmd

import (
	"io"
	"os"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Deps holds injectable dependencies of Cmd.
type Deps struct {
	// Doctors check the hook config of one agent each, in report order.
	Doctors []common.Doctor
	// Project is what the installed hooks must match.
	Project shared.Project
	// Stdout receives the report.
	Stdout     io.Writer
	Getenv     func(string) string
	LookupEnv  func(string) (string, bool)
	Stat       func(string) (os.FileInfo, error)
	ReadFile   func(string) ([]byte, error)
	LookPath   func(string) (string, error)
	IsTerminal func(io.Writer) bool
}
