package module

import (
	"context"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
)

// Env is what wat gives a hook while it runs: the repository it guards and the
// checks of its own module.
type Env interface {
	// Root is the absolute path of the directory that contains .wat/.
	Root() string
	// Checks runs the enabled checks of the hook's module and returns their
	// findings, which is empty when the repository is clean. A non-nil error
	// means a check could not be performed, not that it found violations.
	Checks(ctx context.Context) ([]Finding, error)
}

// Hook is an entrypoint of a module that wat invokes for native agent events.
// Each native event package aliases ResultHook or ObserveHook as its Hook type,
// which implements this interface by decoding nothing itself: wat decodes the
// payload with the Decode of the Target it selected and passes the result to
// Invoke.
type Hook interface {
	// HookName is the hook's name within its module and the key of its
	// [hooks.<name>] table in the module's config. It is never empty.
	HookName() string
	// HookSummary is a one-line description of what the hook does. It may be
	// empty.
	HookSummary() string
	// Targets lists the native events the hook handles, one for a hook of a
	// native event package. It is never empty.
	Targets() []hookkit.Target
	// Invoke runs the hook for one event of the Target t, which must be one of
	// Targets, and ev, which must be the value t.Decode returned. A nil Output
	// means the hook has no opinion. A non-nil error means the hook failed,
	// including when ev is not the event type of t or the hook has no Run; the
	// Output is then nil.
	Invoke(ctx context.Context, env Env, t hookkit.Target, ev hookkit.Event) (hookkit.Output, error)
}

// TargetEvent is a decoded native event that names the Target it was decoded
// for. Every native event package's Event implements it, which is what lets
// ResultHook and ObserveHook be written once for all of them.
type TargetEvent interface {
	hookkit.Event
	// Target returns the native agent, event name and decoder of the event
	// type. It does not depend on the receiver's value, so the zero Event
	// answers it.
	Target() hookkit.Target
}

// ResultHook is the hook of a native event whose handler may answer the agent.
// Native event packages instantiate it as `type Hook = module.ResultHook[Event,
// Output]`, so every such hook has the same fields and the same behavior.
//
// O must be an interface type or a pointer type: Invoke detects "no opinion"
// by comparing the result with the zero value of O, which would panic on a
// non-comparable struct.
type ResultHook[E TargetEvent, O hookkit.Output] struct {
	// Name identifies the hook within its module and is the key of its
	// [hooks.<Name>] table in the module's config. It must be non-empty and
	// unique within the module.
	Name string
	// Summary is a one-line description of what the hook does.
	Summary string
	// Run handles one decoded event. env gives access to the repository and
	// the checks of the hook's module. The zero value of O (nil) means the
	// hook has no opinion; a non-nil error means the hook failed and its
	// output is ignored. Run must be non-nil.
	Run func(ctx context.Context, env Env, e E) (O, error)
}

// HookName returns h.Name.
func (h ResultHook[E, O]) HookName() string { return h.Name }

// HookSummary returns h.Summary.
func (h ResultHook[E, O]) HookSummary() string { return h.Summary }

// Targets returns the single native event of E.
func (ResultHook[E, O]) Targets() []hookkit.Target { return targetsOf[E]() }

// Invoke calls h.Run with ev, which must be an E as decoded by the Decode of
// E's Target. It returns an error when ev is not an E or h.Run is nil. A nil O
// from Run, including a nil pointer, becomes a nil hookkit.Output, never a
// non-nil interface that holds a nil value; an error from Run returns a nil
// Output with that error.
func (h ResultHook[E, O]) Invoke(ctx context.Context, env Env, _ hookkit.Target, ev hookkit.Event) (hookkit.Output, error) {
	e, err := eventAs[E](h.Name, ev)
	if err != nil {
		return nil, err
	}
	if h.Run == nil {
		return nil, noRunError[E](h.Name)
	}
	out, err := h.Run(ctx, env, e)
	if err != nil {
		return nil, err
	}
	var zero O
	if any(out) == any(zero) {
		return nil, nil
	}
	return out, nil
}

// ObserveHook is the hook of a native event whose agent reads no response, so
// the hook only observes. Native event packages instantiate it as
// `type Hook = module.ObserveHook[Event]`.
type ObserveHook[E TargetEvent] struct {
	// Name identifies the hook within its module and is the key of its
	// [hooks.<Name>] table in the module's config. It must be non-empty and
	// unique within the module.
	Name string
	// Summary is a one-line description of what the hook does.
	Summary string
	// Run handles one decoded event. env gives access to the repository and
	// the checks of the hook's module. A non-nil error means the hook failed.
	// Run must be non-nil.
	Run func(ctx context.Context, env Env, e E) error
}

// HookName returns h.Name.
func (h ObserveHook[E]) HookName() string { return h.Name }

// HookSummary returns h.Summary.
func (h ObserveHook[E]) HookSummary() string { return h.Summary }

// Targets returns the single native event of E.
func (ObserveHook[E]) Targets() []hookkit.Target { return targetsOf[E]() }

// Invoke calls h.Run with ev, which must be an E as decoded by the Decode of
// E's Target. It returns an error when ev is not an E or h.Run is nil, and
// otherwise Run's error. The Output is always nil.
func (h ObserveHook[E]) Invoke(ctx context.Context, env Env, _ hookkit.Target, ev hookkit.Event) (hookkit.Output, error) {
	e, err := eventAs[E](h.Name, ev)
	if err != nil {
		return nil, err
	}
	if h.Run == nil {
		return nil, noRunError[E](h.Name)
	}
	return nil, h.Run(ctx, env, e)
}

func targetsOf[E TargetEvent]() []hookkit.Target {
	var zero E
	return []hookkit.Target{zero.Target()}
}

func eventAs[E TargetEvent](name string, ev hookkit.Event) (E, error) {
	e, ok := ev.(E)
	if !ok {
		var zero E
		t := zero.Target()
		return e, fmt.Errorf("%s %s hook %q: got event %T, want %T", t.Agent, t.Event, name, ev, zero)
	}
	return e, nil
}

func noRunError[E TargetEvent](name string) error {
	var zero E
	t := zero.Target()
	return fmt.Errorf("%s %s hook %q: Run is nil", t.Agent, t.Event, name)
}
