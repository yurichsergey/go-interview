package exercise

import (
	"errors"
	"fmt"
	"testing"
)

func TestRootOfWrappedChain(t *testing.T) {
	base := errors.New("disk")
	mid := fmt.Errorf("write: %w", base)
	top := fmt.Errorf("save: %w", mid)
	if got := Root(top); got != base {
		t.Errorf("Root(top) = %v, want the base error %v", got, base)
	}
}

func TestRootOfUnwrappedError(t *testing.T) {
	base := errors.New("alone")
	if got := Root(base); got != base {
		t.Errorf("Root(base) = %v, want base itself", got)
	}
}

func TestRootOfNil(t *testing.T) {
	if got := Root(nil); got != nil {
		t.Errorf("Root(nil) = %v, want nil", got)
	}
}
