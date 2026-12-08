package main

type versionCmd struct{}

func newVersionCmd() command { return &versionCmd{} }

func (versionCmd) run() int {
	return runVersion()
}
