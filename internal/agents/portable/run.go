package portable

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// Run is the handler of a portable hook for the portable event E. A nil *R
// means the hook has no opinion; a non-nil error means the hook failed.
type Run[E, R any] func(ctx context.Context, env hooks.Env, e E) (*R, error)
