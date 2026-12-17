package common

import (
	"strings"
	"testing"
)

func TestAddEvent_DecodeErrorNamesAgent(t *testing.T) {
	t.Parallel()
	var e Events
	target := Target{Agent: "claude", Event: "Ping"}
	AddEvent[struct{}](&e, "claude", target, nil, Responder{})

	_, err := e.Decoders[target]([]byte("not json"))
	if err == nil || !strings.HasPrefix(err.Error(), "claude: decode struct {}: ") {
		t.Fatalf("error = %v", err)
	}
}
