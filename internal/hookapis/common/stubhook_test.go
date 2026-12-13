package common

import "context"

type stubHook struct{ targets []Target }

func stubAdapter(native Hook) PortableAdapter {
	return func(h Hook) (Hook, bool) {
		// Only a stubHook, so a hook still wrapped in a ModuleHook is refused.
		_, portable := h.(stubHook)
		return native, portable && native != nil
	}
}

func (h stubHook) Targets() []Target { return h.targets }

func (stubHook) Invoke(context.Context, Env, Target, Event) (Output, error) {
	return nil, nil
}
