package checkrun

import (
	"io"

	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
)

// Deps holds the injectable dependencies of Run.
type Deps struct {
	// Project locates the repository root.
	Project project.Deps
	// Config reads the module config files.
	Config config.Deps
	// Modules builds every module wat knows with the settings of the
	// setting.Store it is given; config files may only name these.
	Modules func(setting.Store) *modules.Registry
	// Stdout receives findings, one per line.
	Stdout io.Writer
	// Stderr receives usage and configuration errors and the errors checks
	// return.
	Stderr io.Writer
}
