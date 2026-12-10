package doctor

import (
	"strings"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Run executes all doctor checks in order and returns the combined results:
// the .wat/ project and configuration state from ctx, and the installed hook
// entries against the events the repository's enabled hooks target.
func Run(deps Deps, ctx Context) []Result {
	var results []Result

	if ctx.WatErr != nil {
		results = append(results, Result{
			Group:   "project",
			Status:  Fail,
			Message: firstLine(ctx.WatErr.Error()),
			Fix:     "run wat init",
		})
		return append(results, Install(deps, ctx)...)
	}
	results = append(results, Result{Group: "project", Status: Pass, Message: ".wat/ found at " + ctx.WatDir})

	if ctx.ConfigErr != nil {
		results = append(results, Result{
			Group:   "config",
			Status:  Fail,
			Message: ctx.ConfigErr.Error(),
			Fix:     "fix the .wat/*.toml files named above and re-run wat doctor",
		})
	} else {
		results = append(results, Result{
			Group:   "config",
			Status:  Pass,
			Message: ".wat/ configuration is valid",
		})
	}
	return append(results, Install(deps, ctx)...)
}

// Context carries the project state that the install checks verify.
type Context struct {
	// WatDir is the .wat/ directory of the project; it is empty when WatErr
	// is set.
	WatDir string
	// WatErr is why no .wat/ directory was found.
	WatErr error
	// Hooks are the enabled hooks whose native events wat install registers.
	// Nil holds none. It is nil when WatErr or ConfigErr is set.
	Hooks []common.Hook
	// ConfigErr is why the configuration could not be loaded.
	ConfigErr error
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
