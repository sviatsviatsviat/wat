package route

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
)

// Set supplies the routes of one portable event. A portable event package
// implements it with an empty struct, so its Hook is an instantiation of Hook
// or ObserveHook that finds its routes through the type and module code keeps
// writing Hook literals.
type Set[E, R any] interface {
	// Routes returns one Route per native event the portable event covers. The
	// slice is shared by every caller and must not be modified.
	Routes() []Route[E, R]
}

// Hook is a module hook for a portable event E whose agents read a result R.
// Name and Summary identify it in its module and Run handles each E. S names
// the routes, see Set.
type Hook[E, R any, S Set[E, R]] struct {
	// Name identifies the hook within its module and is the key of its
	// [hooks.<Name>] table in the module's config. It must be non-empty and
	// unique within the module.
	Name string
	// Summary is a one-line description of what the hook does.
	Summary string
	// Run handles one event. env gives access to the repository and the checks
	// of the hook's module. A nil result means the hook has no opinion; a
	// non-nil error means the hook failed and its result is ignored. Run must
	// be non-nil.
	Run Run[E, R]
}

var _ module.Hook = Hook[struct{}, struct{}, noRoutes]{}

// HookName returns h.Name.
func (h Hook[E, R, S]) HookName() string { return h.Name }

// HookSummary returns h.Summary.
func (h Hook[E, R, S]) HookSummary() string { return h.Summary }

// Targets returns the native event of every route of S.
func (Hook[E, R, S]) Targets() []hookkit.Target {
	var s S
	return Targets(s.Routes())
}

// Invoke maps ev, which must be an event of one of Targets decoded with that
// Target's Decode, to an E, calls h.Run and maps its result to the native
// output of ev's agent. The Output is nil when Run returns a nil result or
// the agent reads no response to this native event. It returns an error when
// ev has another type, h.Run is nil, h.Run fails or its result cannot be
// represented.
func (h Hook[E, R, S]) Invoke(ctx context.Context, env module.Env, _ hookkit.Target, ev hookkit.Event) (hookkit.Output, error) {
	var s S
	return Invoke(ctx, env, h.Name, s.Routes(), h.Run, ev)
}

// ObserveHook is a module hook for a portable event E that no agent answers:
// Run only observes it. Name and Summary identify it in its module. S names
// the routes, see Set.
type ObserveHook[E any, S Set[E, None]] struct {
	// Name identifies the hook within its module and is the key of its
	// [hooks.<Name>] table in the module's config. It must be non-empty and
	// unique within the module.
	Name string
	// Summary is a one-line description of what the hook does.
	Summary string
	// Run handles one event. env gives access to the repository and the checks
	// of the hook's module. A non-nil error means the hook failed. Run must be
	// non-nil.
	Run func(ctx context.Context, env module.Env, e E) error
}

var _ module.Hook = ObserveHook[struct{}, noObserveRoutes]{}

// HookName returns h.Name.
func (h ObserveHook[E, S]) HookName() string { return h.Name }

// HookSummary returns h.Summary.
func (h ObserveHook[E, S]) HookSummary() string { return h.Summary }

// Targets returns the native event of every route of S.
func (ObserveHook[E, S]) Targets() []hookkit.Target {
	var s S
	return Targets(s.Routes())
}

// Invoke maps ev, which must be an event of one of Targets decoded with that
// Target's Decode, to an E and calls h.Run. The Output is always nil. It
// returns an error when ev has another type, h.Run is nil or h.Run fails.
func (h ObserveHook[E, S]) Invoke(ctx context.Context, env module.Env, _ hookkit.Target, ev hookkit.Event) (hookkit.Output, error) {
	var s S
	return InvokeObserve(ctx, env, h.Name, s.Routes(), h.Run, ev)
}

// noRoutes and noObserveRoutes only instantiate Hook and ObserveHook for the
// module.Hook assertions above.
type noRoutes struct{}

// Routes returns no routes.
func (noRoutes) Routes() []Route[struct{}, struct{}] { return nil }

type noObserveRoutes struct{}

// Routes returns no routes.
func (noObserveRoutes) Routes() []Route[struct{}, None] { return nil }
