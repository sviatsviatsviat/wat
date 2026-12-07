package common

import (
	"context"
	"fmt"
)

// Env is what wat gives a hook while it runs: the repository it guards and the
// settings of its own module.
type Env interface {
	// Root is the absolute path of the directory that contains .wat/.
	Root() string
	// Settings is the module's hook settings as the repository configured them:
	// the value Module.Settings returned, with the keys of the module file's
	// [hooks] table read into it. It is nil when the module takes none. All
	// of the module's hooks share the value, so a hook must not modify it. A hook
	// reads it with SettingsOf, which names the type.
	Settings() any
}

// Hook is an entrypoint of a module that wat invokes for native agent events.
// ResultHook and ObserveHook implement it for one native event,
// which implements this interface by decoding nothing itself: wat decodes the
// payload with the Decode of the Target it selected and passes the result to
// Invoke.
type Hook interface {
	// Targets lists the native events the hook handles, one for a hook of a
	// native event package. It is never empty.
	Targets() []Target
	// Invoke runs the hook for one event of the Target t, which must be one of
	// Targets, and ev, which must be the value t.Decode returned. A nil Output
	// means the hook has no opinion. A non-nil error means the hook failed,
	// including when ev is not the event type of t or the hook has no Run; the
	// Output is then nil.
	Invoke(ctx context.Context, env Env, t Target, ev Event) (Output, error)
}

func targetsOf[E Event]() []Target {
	var zero E
	return []Target{zero.Target()}
}

func invocationEvent[E Event](ev Event, hasRun bool) (E, error) {
	e, ok := ev.(E)
	if !ok {
		var zero E
		t := zero.Target()
		return e, fmt.Errorf("%s %s hook: got event %T, want %T", t.Agent, t.Event, ev, zero)
	}
	if !hasRun {
		var zero E
		t := zero.Target()
		return e, fmt.Errorf("%s %s hook: Run is nil", t.Agent, t.Event)
	}
	return e, nil
}

// Group is one hook made of the hooks of several native events, such as the
// native hooks a portable event package builds for the agents it covers. Its
// Targets are those of its hooks in order, and Invoke runs the first hook that
// handles the Target it is given. The zero Group targets nothing.
type Group []Hook

// Targets returns the Targets of every hook of g, in order.
func (g Group) Targets() []Target {
	var out []Target
	for _, h := range g {
		out = append(out, h.Targets()...)
	}
	return out
}

// Invoke calls Invoke of the first hook of g whose Targets include t, which
// is matched by agent and event name. It returns an error when no hook of g
// handles t.
func (g Group) Invoke(ctx context.Context, env Env, t Target, ev Event) (Output, error) {
	for _, h := range g {
		for _, ht := range h.Targets() {
			if ht.Agent == t.Agent && ht.Event == t.Event {
				return h.Invoke(ctx, env, t, ev)
			}
		}
	}
	return nil, fmt.Errorf("no hook handles %s %s", t.Agent, t.Event)
}

// Manifest is how one agent adopts portable hooks. Each agent declares its own,
// and wat consults it to resolve the portable hooks of modules.
type Manifest interface {
	// Adopt returns the native hook of the agent that runs h. It returns false
	// when h is nil, already native, or unsupported by the agent.
	Adopt(h Hook) (Hook, bool)
}
