package checkrun

import (
	"io"

	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
)

// Deps holds the injectable dependencies of Run.
type Deps struct {
	// Project locates the repository root.
	Project project.Deps
	// Config reads the module config files.
	Config config.Deps
	// Modules is every module wat knows; config files may only name these.
	Modules []modules.Module
	// Stdout receives findings, one per line.
	Stdout io.Writer
	// Stderr receives usage and configuration errors and the errors checks
	// return.
	Stderr io.Writer
}
