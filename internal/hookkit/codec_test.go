package hookkit

import (
	"errors"
	"strings"
	"testing"
)

func TestCodec_WrapDecodeError(t *testing.T) {
	t.Parallel()
	decodeErr := errors.New("decode payload")
	c := NewCodec("claude", decodeErr)
	cause := errors.New("bad json")
	err := c.WrapDecodeError(struct{}{}, cause)
	if !errors.Is(err, decodeErr) || !errors.Is(err, cause) {
		t.Fatalf("errors.Is = false: %v", err)
	}
	if !strings.Contains(err.Error(), "claude: decode struct {}") {
		t.Fatalf("error = %v", err)
	}
}
