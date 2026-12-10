package modules

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Module is a unit of repository policy compiled into wat. A repository
// enables it by committing .wat/<Name>.toml. The Registry builds every module
// with the settings of its file and guards the checks and hooks of one the
// repository has not enabled, so that a caller may use Checks and Hooks as
// they are.
type Module struct {
	// Name is the module's identifier: the stem of its config file, the
	// prefix of its findings and the first part of a "module/check" argument
	// to wat check. It must be lower-case letters and digits in groups separated by single
	// hyphens, and unique among modules; a test of the compiled modules
	// checks both.
	Name string
	// Summary is a one-line description of what the module is for.
	Summary string
	// Checks are every check of the module, in the order wat check runs them,
	// each with Enabled reporting whether the repository switched it on. The
	// zero value is a module without checks.
	Checks []checksapi.Check
	// Hooks are the hooks of the module, in the order wat hook invokes them for
	// an event that several of them handle. They are active whenever the
	// repository enables the module, and the events wat install registers for
	// it are their Targets. It is nil for a module the repository has not
	// enabled, so that nothing can call its hooks. The zero value is a module
	// without hooks.
	Hooks []common.Hook

	// off is set when the repository has not enabled the module.
	off bool
}

// Enabled reports whether the repository enabled the module. A Module that
// the Registry did not build is enabled.
func (m Module) Enabled() bool {
	return !m.off
}
