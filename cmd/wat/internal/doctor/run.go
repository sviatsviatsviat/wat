package doctor

import (
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Run executes all doctor checks in order and returns the combined results:
// the .wat/ project, its module configuration validated against the modules
// that build returns with the settings of the setting.Store it is given, and
// the installed hook entries against the events the enabled hooks target.
func Run(deps Deps, build func(setting.Store) []modules.Module) []Result {
	var results []Result
	ctx := Context{}

	root, err := project.ResolveRoot(project.Deps{Getenv: deps.Getenv, Getwd: deps.Getwd, Stat: deps.Stat})
	if err != nil {
		ctx.WatErr = err
		results = append(results, Result{
			Group:   "project",
			Status:  Fail,
			Message: firstLine(err.Error()),
			Fix:     "run wat init",
		})
		return append(results, Install(deps, ctx)...)
	}
	ctx.WatDir = project.Dir(root)
	results = append(results, Result{Group: "project", Status: Pass, Message: ".wat/ found at " + ctx.WatDir})

	cfg, err := config.Load(ctx.WatDir, build, config.Deps{ReadDir: deps.ReadDir, ReadFile: deps.ReadFile})
	if err != nil {
		ctx.ConfigErr = err
		results = append(results, Result{
			Group:   "config",
			Status:  Fail,
			Message: err.Error(),
			Fix:     "fix the .wat/*.toml files named above and re-run wat doctor",
		})
	} else {
		ctx.Config = cfg
		enabled := 0
		for _, m := range cfg.Modules {
			if m.Enabled() {
				enabled++
			}
		}
		results = append(results, Result{
			Group:   "config",
			Status:  Pass,
			Message: fmt.Sprintf("%d module(s) enabled", enabled),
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
	// Config is the loaded module configuration, whose enabled hooks give
	// the native events that wat install registers. It is nil when WatErr or
	// ConfigErr is set.
	Config *config.Config
	// ConfigErr is set when the module configuration is invalid, so that
	// Config cannot be trusted.
	ConfigErr error
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
