package doctor

import (
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Run executes all doctor checks in order and returns the combined results:
// the .wat.json project and configuration state from ctx, and the installed
// hook entries against the events the repository's enabled hooks target.
func Run(deps Deps, ctx Context) []Result {
	var results []Result

	if ctx.ProjectErr != nil {
		results = append(results, Result{
			Group:   "project",
			Status:  Fail,
			Message: firstLine(ctx.ProjectErr.Error()),
			Fix:     "run wat init",
		})
		return append(results, Install(deps, ctx)...)
	}
	results = append(results, Result{Group: "project", Status: Pass, Message: fmt.Sprintf("%s found in %s", project.FileName, ctx.Root)})

	if ctx.ConfigErr != nil {
		results = append(results, Result{
			Group:   "config",
			Status:  Fail,
			Message: ctx.ConfigErr.Error(),
			Fix:     fmt.Sprintf("fix the problems named above in %s and re-run wat doctor", project.FileName),
		})
	} else {
		results = append(results, Result{
			Group:   "config",
			Status:  Pass,
			Message: fmt.Sprintf("%s configuration is valid", project.FileName),
		})
	}
	return append(results, Install(deps, ctx)...)
}

// Context carries the project state that the install checks verify.
type Context struct {
	// Root is the directory that holds .wat.json; it is empty when ProjectErr
	// is set.
	Root string
	// ProjectErr is why no .wat.json was found.
	ProjectErr error
	// Hooks are the enabled hooks whose native events wat install registers.
	// Nil holds none. It is nil when ProjectErr or ConfigErr is set.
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
