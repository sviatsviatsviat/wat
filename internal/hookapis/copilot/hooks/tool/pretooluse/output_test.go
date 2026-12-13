package pretooluse

import "testing"

func TestOutput(t *testing.T) {
	if out := (&Output{}); out.IsZero() || out.Stop() {
		t.Fatal("want an output that is sent and does not stop the chain")
	}
}
