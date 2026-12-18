package doctorcmd

import (
	"io"
	"os"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"

	"github.com/sviatsviatsviat/wat/internal/core/cli"
	"github.com/sviatsviatsviat/wat/internal/core/doctor"
)

// Deps holds injectable dependencies of Cmd.
type Deps struct {
	// Doctors check the hook config of one agent each, in report order.
	Doctors []doctor.Doctor
	// Root is the absolute path of the directory wat runs in, empty when it could
	// not be determined.
	Root string
	// ConfigPath is the path of the project configuration relative to Root.
	ConfigPath string
	// GetHooks returns the enabled hooks of an agent, in invocation order.
	GetHooks func(agent string) []hooks.Hook
	// LoadErr is why the project or its configuration could not be loaded. Run
	// reports it.
	LoadErr error
	// Stdout receives the report.
	Stdout io.Writer
	// SetResult receives exit code 4 when any reported check failed.
	SetResult cli.SetResult
	Getenv    func(string) string
	LookupEnv func(string) (string, bool)
	Stat      func(string) (os.FileInfo, error)
	ReadFile  func(string) ([]byte, error)
	// Executable returns the path of the running wat, which wat install
	// names by default.
	Executable       func() (string, error)
	IsTerminal       func(io.Writer) bool
	ParseHookCommand hooks.HookCommandParser
}
