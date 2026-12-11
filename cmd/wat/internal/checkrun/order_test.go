package checkrun

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

// order records the checks that ran, in run order.
type order struct{ ran []string }

// check returns the check name, which records its run and then calls f, unless
// f is nil.
func (o *order) check(name string, f func(*checksapi.Repo) error) hooktest.Check {
	return hooktest.Check{Name: name, Run: func(_ context.Context, repo *checksapi.Repo) error {
		o.ran = append(o.ran, name)
		if f == nil {
			return nil
		}
		return f(repo)
	}}
}
