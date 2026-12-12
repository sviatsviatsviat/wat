package doctor

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Run executes all doctor checks in order: the configuration state from ctx,
// then the installed hook entries.
func Run(deps Deps, ctx Context) []Result {
	result := Result{
		Group:   "config",
		Status:  pass,
		Message: fmt.Sprintf("%s configuration is valid", config.FileName),
	}
	_, statErr := deps.Stat(filepath.Join(ctx.Root, config.FileName))
	switch {
	case ctx.ConfigErr != nil:
		result.Status = fail
		result.Message = ctx.ConfigErr.Error()
		result.Fix = fmt.Sprintf("fix the problems named above in %s and re-run wat doctor", config.FileName)
	case errors.Is(statErr, os.ErrNotExist):
		result.Message = fmt.Sprintf("no %s in %s; the defaults apply", config.FileName, ctx.Root)
	}
	return append([]Result{result}, install(deps, ctx)...)
}

// Context carries the project state that the install checks verify.
type Context struct {
	// Root is the directory wat runs in.
	Root string
	// Hooks are the enabled hooks whose native events wat install registers.
	// Nil holds none. It is nil when ConfigErr is set.
	Hooks []common.Hook
	// ConfigErr is why the configuration could not be loaded.
	ConfigErr error
}
