package misnamed

const step = 1

func parseArgs() int { return step } // want `parseArgs is the only member of func.go, so it belongs in parseargs.go`
