package common

import (
	"strings"
	"testing"
)

func TestNewDecoder_DecodeErrorNamesAgent(t *testing.T) {
	t.Parallel()
	_, err := NewDecoder[struct{}]("claude", nil)([]byte("not json"))
	if err == nil || !strings.HasPrefix(err.Error(), "claude: decode struct {}: ") {
		t.Fatalf("error = %v", err)
	}
}
