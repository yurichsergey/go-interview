package exercise

import "testing"

func TestFirstResponse(t *testing.T) {
	t.Run("no functions", func(t *testing.T) {
		if got := FirstResponse(); got != "" {
			t.Errorf("FirstResponse() = %q, want empty string", got)
		}
	})

	t.Run("single function", func(t *testing.T) {
		got := FirstResponse(func() string { return "only" })
		if got != "only" {
			t.Errorf("FirstResponse() = %q, want %q", got, "only")
		}
	})

	t.Run("fast one wins", func(t *testing.T) {
		// slow cannot finish until release is closed, so the result is
		// always "fast". Closing release at the end lets slow exit.
		release := make(chan struct{})
		defer close(release)

		slow := func() string {
			<-release
			return "slow"
		}
		fast := func() string { return "fast" }

		if got := FirstResponse(slow, fast); got != "fast" {
			t.Errorf("FirstResponse() = %q, want %q", got, "fast")
		}
	})
}
