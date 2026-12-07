package common

import "context"

// ObserveHook is the hook of a native event whose agent reads no response, so
// the hook only observes. Native event packages instantiate it as
// `type Hook = module.ObserveHook[Event]`.
type ObserveHook[E TargetEvent] struct {
	// Run handles one decoded event. env gives access to the repository and
	// the checks of the hook's module. A non-nil error means the hook failed.
	// Run must be non-nil.
	Run func(ctx context.Context, env Env, e E) error
}

// Targets returns the single native event of E.
func (ObserveHook[E]) Targets() []Target { return targetsOf[E]() }

// Invoke calls h.Run with ev, which must be an E as decoded by the Decode of
// E's Target. It returns an error when ev is not an E or h.Run is nil, and
// otherwise Run's error. The Output is always nil.
func (h ObserveHook[E]) Invoke(ctx context.Context, env Env, target Target, ev Event) (Output, error) {
	adapter := ResultHook[E, Output]{}
	if h.Run != nil {
		adapter.Run = func(ctx context.Context, env Env, e E) (Output, error) {
			return nil, h.Run(ctx, env, e)
		}
	}
	return adapter.Invoke(ctx, env, target, ev)
}
