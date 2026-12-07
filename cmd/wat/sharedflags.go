package main

// sharedFlags holds CLI flags reused across subcommands. Each field holds the
// parsed value of its flag, or the flag's default when the command line does
// not set it or the subcommand does not register it.
type sharedFlags struct {
	agent      string
	event      string
	failClosed bool
}
