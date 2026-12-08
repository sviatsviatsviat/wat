package main

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
)

type installCmd struct {
	Agent   string `default:"all" help:"agent dialect to install for (claude, copilot, cursor, all)"`
	WatPath string `help:"path to wat executable (defaults to resolving wat from PATH)"`
}

func newInstallCmd() command { return &installCmd{} }

func (c installCmd) run() int {
	plan, err := installcfg.ParseAgentPlan(c.Agent)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "wat install: %v\n", err)
		return exitUsage
	}
	deps := watInstallDepsFn()
	if err := installcfg.Install(installcfg.Config{
		Agents:  plan,
		WatPath: c.WatPath,
		Modules: deps.Modules,
	}, deps.Deps); err != nil {
		_, _ = fmt.Fprintf(stderr, "wat install: %v\n", err)
		return exitRuntimeFailure
	}
	return exitOK
}
