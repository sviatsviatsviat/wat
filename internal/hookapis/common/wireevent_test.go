package common

type wireEvent struct {
	HookEventName string `json:"hook_event_name"`
}

func (e wireEvent) EventName() string { return e.HookEventName }
