package hooktest

import (
	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
)

type recorder struct {
	*modules.Registry
	checks []checksapi.Check
}

func (r *recorder) AddCheck(_ bool, c checksapi.Check) {
	r.checks = append(r.checks, c)
}
