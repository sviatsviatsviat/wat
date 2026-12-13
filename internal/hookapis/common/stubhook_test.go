package common

import "context"

type stubHook struct{ targets []Target }

func stubAdapter(native Hook) PortableAdapter {
	return func(Hook) (Hook, bool) { return native, native != nil }
}

func (h stubHook) Targets() []Target { return h.targets }

func (stubHook) Invoke(context.Context, Env, Target, Event) (Output, error) {
	return nil, nil
}
