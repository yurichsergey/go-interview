package exercise

import (
	"errors"
	"fmt"
	"testing"
)

func TestIsMatchesByCode(t *testing.T) {
	notFound := StatusError{Code: 404, Msg: "not found"}
	wrapped := fmt.Errorf("get page: %w", notFound)
	if !errors.Is(wrapped, StatusError{Code: 404}) {
		t.Error("errors.Is(wrapped 404, StatusError{Code: 404}) = false, want true")
	}
	if errors.Is(wrapped, StatusError{Code: 500}) {
		t.Error("errors.Is(wrapped 404, StatusError{Code: 500}) = true, want false")
	}
}

func TestZeroCodeMatchesAny(t *testing.T) {
	err := StatusError{Code: 503, Msg: "down"}
	if !errors.Is(err, StatusError{}) {
		t.Error("errors.Is(503, StatusError{}) = false, want true (zero code matches any)")
	}
}

func TestOtherTypesDoNotMatch(t *testing.T) {
	err := StatusError{Code: 404, Msg: "not found"}
	if errors.Is(err, errors.New("404 not found")) {
		t.Error("a StatusError matched a plain error, want no match")
	}
}
