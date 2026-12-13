package common

// Level says how bad a Finding is.
type Level int

// The levels: a Warn keeps hooks from running, a Fail is a broken install.
const (
	Pass Level = iota
	Warn
	Fail
)
