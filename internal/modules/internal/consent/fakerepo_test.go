package consent

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/modules/internal/branch"
)

// fakeRepo is a Repo that returns canned answers and counts its calls.
type fakeRepo struct {
	changes    []branch.Change
	changesErr error
	state      string
	stateErr   error
	stateCalls int
}

func (r *fakeRepo) Changes(context.Context, string) ([]branch.Change, error) {
	return r.changes, r.changesErr
}

func (r *fakeRepo) StateDir(context.Context) (string, error) {
	r.stateCalls++
	return r.state, r.stateErr
}
