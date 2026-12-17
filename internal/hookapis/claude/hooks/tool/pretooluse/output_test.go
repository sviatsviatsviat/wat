package pretooluse

import "testing"

func TestOutput(t *testing.T) {
	if out := (&Output{}); out.Stop() {
		t.Fatal("want an output that does not stop the chain")
	}
}
