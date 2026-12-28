package exercise

import (
	"errors"
	"testing"
	"time"
)

// receive waits for a value from ch, and fails the test if none arrives.
func receive(t *testing.T, ch <-chan any) any {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(time.Second):
		t.Fatal("GoSafe did not send a result within 1s")
		return nil
	}
}

func TestGoSafe(t *testing.T) {
	t.Run("returns normally", func(t *testing.T) {
		if got := receive(t, GoSafe(func() {})); got != nil {
			t.Errorf("GoSafe(normal) sent %v, want nil", got)
		}
	})

	t.Run("panic with a string", func(t *testing.T) {
		got := receive(t, GoSafe(func() { panic("boom") }))
		if got != "boom" {
			t.Errorf("GoSafe(panic) sent %v, want %q", got, "boom")
		}
	})

	t.Run("panic with an error", func(t *testing.T) {
		err := errors.New("bad input")
		got := receive(t, GoSafe(func() { panic(err) }))
		if got != any(err) {
			t.Errorf("GoSafe(panic error) sent %v, want %v", got, err)
		}
	})
}
