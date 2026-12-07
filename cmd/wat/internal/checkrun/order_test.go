package checkrun

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// order records the checks that ran, in run order.
type order struct{ ran []string }

func (o *order) check(name string, f func(*checksapi.Repo) error) checksapi.Check {
	return checksapi.Check{Name: name, Run: func(_ context.Context, repo *checksapi.Repo) error {
		o.ran = append(o.ran, name)
		if f == nil {
			return nil
		}
		return f(repo)
	}}
}
