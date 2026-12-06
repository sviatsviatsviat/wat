package doctor

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/run"
)

// Run executes all doctor checks in order and returns the combined results:
// the .wat/ project, its module configuration validated against mods, and the
// installed hook entries against the events the enabled modules register.
func Run(deps Deps, mods []module.Module) []Result {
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

	cfg, err := config.Load(ctx.WatDir, mods, config.Deps{ReadDir: deps.ReadDir, ReadFile: deps.ReadFile})
	if err != nil {
		ctx.ManifestErr = err
		results = append(results, Result{
			Group:   "config",
			Status:  Fail,
			Message: err.Error(),
			Fix:     "fix the .wat/*.toml files named above and re-run wat doctor",
		})
	} else {
		ctx.Manifest = run.Inspect(cfg.Hooks()...)
		results = append(results, Result{
			Group:   "config",
			Status:  Pass,
			Message: fmt.Sprintf("%d module(s) enabled", len(cfg.Modules)),
		})
	}
	return append(results, Install(deps, ctx)...)
}
