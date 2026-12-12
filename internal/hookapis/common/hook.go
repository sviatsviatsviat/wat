package common

import (
	"context"
	"fmt"
)

// Env is what a running hook gets: the repository it guards. Settings are not
// part of it; the module binds them when building the hook.
type Env interface {
	// Root is the absolute path of the directory that contains .wat.json.
	Root() string
}

// Hook is a module's entrypoint for native agent events. wat decodes the
// payload with the selected Target's Decode and passes the result to Invoke.
type Hook interface {
	// Targets lists the native events the hook handles, one for a hook of a
	// native event package. It is never empty.
	Targets() []Target
	// Invoke runs the hook for ev, which t.Decode returned. A nil Output means
	// no opinion; on error, including a wrong event type, Output is nil.
	Invoke(ctx context.Context, env Env, t Target, ev Event) (Output, error)
}

// Group combines hooks of several native events. Invoke runs the first that
// handles the Target. The zero Group targets nothing.
type Group []Hook

// Targets returns the Targets of every hook of g, in order.
func (g Group) Targets() []Target {
	var out []Target
	for _, h := range g {
		out = append(out, h.Targets()...)
	}
	return out
}

// Invoke calls the first hook of g that targets t, matched by agent and event
// name, and errors when none does.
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

// Manifest is how one agent adopts portable hooks. Each agent declares its own
// and adds it to the Registry that wat resolves the portable hooks of modules
// with.
type Manifest interface {
	// Adopt returns the native hook of the agent that runs h. It returns false
	// when h is nil, already native, or unsupported by the agent.
	Adopt(h Hook) (Hook, bool)
}
