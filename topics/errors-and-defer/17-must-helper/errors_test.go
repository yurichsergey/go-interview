package exercise

import (
	"errors"
	"strconv"
	"testing"
)

func TestMustReturnsValue(t *testing.T) {
	if got := Must(strconv.Atoi("42")); got != 42 {
		t.Errorf("Must(Atoi(42)) = %d, want 42", got)
	}
}

func TestMustPanicsWithError(t *testing.T) {
	defer func() {
		r := recover()
		err, ok := r.(error)
		if !ok || !errors.Is(err, strconv.ErrSyntax) {
			t.Errorf("recovered %v, want the strconv error", r)
		}
	}()
	Must(strconv.Atoi("x"))
	t.Error("Must did not panic on an error")
}
