package consenttest

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
)

// Repo is a consent.Repo with canned results. The zero value reports no change
// and has no state directory.
type Repo struct {
	// Result is what Changes returns.
	Result []branch.Change
	// State is what StateDir returns: a directory that the test owns.
	State string
	// Err is the error Changes returns beside Result.
	Err error
	// Calls counts the calls of Changes.
	Calls int
}

// Changes counts the call and returns Result and Err.
func (r *Repo) Changes(context.Context, string) ([]branch.Change, error) {
	r.Calls++
	return r.Result, r.Err
}

// StateDir returns State.
func (r *Repo) StateDir(context.Context) (string, error) { return r.State, nil }
