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
	// Run handles one decoded event. env gives access to the repository and
	// the checks of the hook's module. The zero value of O (nil) means the
	// hook has no opinion; a non-nil error means the hook failed and its
	// output is ignored. Run must be non-nil.
	Run func(ctx context.Context, env Env, e E) (O, error)
}

// Targets returns the single native event of E.
func (ResultHook[E, O]) Targets() []hookkit.Target { return targetsOf[E]() }

// Invoke calls h.Run with ev, which must be an E as decoded by the Decode of
// E's Target. It returns an error when ev is not an E or h.Run is nil. A nil O
// from Run, including a nil pointer, becomes a nil hookkit.Output, never a
// non-nil interface that holds a nil value; an error from Run returns a nil
// Output with that error.
func (h ResultHook[E, O]) Invoke(ctx context.Context, env Env, _ hookkit.Target, ev hookkit.Event) (hookkit.Output, error) {
	e, err := eventAs[E](ev)
	if err != nil {
		return nil, err
	}
	if h.Run == nil {
		return nil, noRunError[E]()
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
	// Run handles one decoded event. env gives access to the repository and
	// the checks of the hook's module. A non-nil error means the hook failed.
	// Run must be non-nil.
	Run func(ctx context.Context, env Env, e E) error
}

// Targets returns the single native event of E.
func (ObserveHook[E]) Targets() []hookkit.Target { return targetsOf[E]() }

// Invoke calls h.Run with ev, which must be an E as decoded by the Decode of
// E's Target. It returns an error when ev is not an E or h.Run is nil, and
// otherwise Run's error. The Output is always nil.
func (h ObserveHook[E]) Invoke(ctx context.Context, env Env, _ hookkit.Target, ev hookkit.Event) (hookkit.Output, error) {
	e, err := eventAs[E](ev)
	if err != nil {
		return nil, err
	}
	if h.Run == nil {
		return nil, noRunError[E]()
	}
	return nil, h.Run(ctx, env, e)
}

func targetsOf[E TargetEvent]() []hookkit.Target {
	var zero E
	return []hookkit.Target{zero.Target()}
}

func eventAs[E TargetEvent](ev hookkit.Event) (E, error) {
	e, ok := ev.(E)
	if !ok {
		var zero E
		t := zero.Target()
		return e, fmt.Errorf("%s %s hook: got event %T, want %T", t.Agent, t.Event, ev, zero)
	}
	return e, nil
}

func noRunError[E TargetEvent]() error {
	var zero E
	t := zero.Target()
	return fmt.Errorf("%s %s hook: Run is nil", t.Agent, t.Event)
}

// Group is one hook made of the hooks of several native events, such as the
// native hooks a portable event package builds for the agents it covers. Its
// Targets are those of its hooks in order, and Invoke runs the first hook that
// handles the Target it is given. The zero Group targets nothing.
type Group []Hook

// Targets returns the Targets of every hook of g, in order.
func (g Group) Targets() []hookkit.Target {
	var out []hookkit.Target
	for _, h := range g {
		out = append(out, h.Targets()...)
	}
	return out
}

// Invoke calls Invoke of the first hook of g whose Targets include t, which
// is matched by agent and event name. It returns an error when no hook of g
// handles t.
func (g Group) Invoke(ctx context.Context, env Env, t hookkit.Target, ev hookkit.Event) (hookkit.Output, error) {
	for _, h := range g {
		for _, ht := range h.Targets() {
			if ht.Agent == t.Agent && ht.Event == t.Event {
				return h.Invoke(ctx, env, t, ev)
			}
		}
	}
	return nil, fmt.Errorf("no hook handles %s %s", t.Agent, t.Event)
}

// PortableHook is a Hook declared against a portable event instead of native
// ones, such as the Hook of a package under internal/portable. It has no Targets
// of its own, and Invoke fails: wat replaces it with the native hooks of the
// agents that support its event, using their Manifests, before it validates,
// installs or runs anything.
type PortableHook interface {
	Hook
	// PortableEvent names the portable event the hook handles, for example
	// "PreTool". It is never empty.
	PortableEvent() string
}

// Manifest is how one agent adopts portable hooks. Each agent declares its own,
// and wat consults it to resolve the PortableHooks of modules.
type Manifest interface {
	// Adopt returns the native hook of the agent that runs h, and false when
	// the agent has no native event for h's portable event or does not know h.
	Adopt(h PortableHook) (Hook, bool)
}

// Resolve returns mods with every PortableHook in their Hooks replaced, in
// place, by a Group of the hooks that the manifests adopt it as, in manifest
// order. That Group targets nothing when no manifest adopts the hook, which
// Validate rejects. Other hooks are kept. Neither mods nor their Hooks slices
// are modified.
func Resolve(mods []Module, manifests ...Manifest) []Module {
	out := make([]Module, len(mods))
	for i, m := range mods {
		out[i] = m
		if m.Hooks == nil {
			continue
		}
		out[i].Hooks = make([]Hook, len(m.Hooks))
		for j, h := range m.Hooks {
			out[i].Hooks[j] = h
			if p, ok := h.(PortableHook); ok {
				out[i].Hooks[j] = adopted(p, manifests)
			}
		}
	}
	return out
}

func adopted(h PortableHook, manifests []Manifest) Group {
	var g Group
	for _, m := range manifests {
		if native, ok := m.Adopt(h); ok {
			g = append(g, native)
		}
	}
	return g
}
