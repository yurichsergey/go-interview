package exercise

import (
	"fmt"
	"slices"
	"testing"
)

func TestTakeTurns(t *testing.T) {
	got := TakeTurns(2)
	want := []string{"ping 1", "pong 1", "ping 2", "pong 2"}
	if !slices.Equal(got, want) {
		t.Errorf("TakeTurns(2) = %v, want %v", got, want)
	}
}

func TestTakeTurnsMoreRounds(t *testing.T) {
	got := TakeTurns(5)
	if len(got) != 10 {
		t.Fatalf("TakeTurns(5) has %d entries, want 10", len(got))
	}
	for i, entry := range got {
		name := "ping"
		if i%2 == 1 {
			name = "pong"
		}
		if want := fmt.Sprintf("%s %d", name, i/2+1); entry != want {
			t.Errorf("entry %d = %q, want %q", i, entry, want)
		}
	}
}

func TestTakeTurnsZero(t *testing.T) {
	if got := TakeTurns(0); len(got) != 0 {
		t.Errorf("TakeTurns(0) = %v, want no entries", got)
	}
}
