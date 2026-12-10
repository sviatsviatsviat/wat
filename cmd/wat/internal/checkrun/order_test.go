package checkrun

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// order records the checks that ran, in run order.
type order struct{ ran []string }

// check returns the Plain check name of the module of src, which records its
// run and then calls f, unless f is nil.
func (o *order) check(src setting.Source, name string, f func(*checksapi.Repo) error) checksapi.Check {
	return checksapi.Plain(src, name, "", func(_ context.Context, repo *checksapi.Repo) error {
		o.ran = append(o.ran, name)
		if f == nil {
			return nil
		}
		return f(repo)
	})
}
