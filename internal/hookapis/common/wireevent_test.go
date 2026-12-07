package common

type wireEvent struct {
	HookEventName string `json:"hook_event_name"`
}

func (e wireEvent) Target() Target { return Target{Event: e.HookEventName} }
