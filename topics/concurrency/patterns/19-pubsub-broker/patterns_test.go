package exercise

import (
	"slices"
	"testing"
	"time"
)

// collect reads from ch until it is closed, or until the timeout passes.
func collect(t *testing.T, ch <-chan string) []string {
	t.Helper()
	var got []string
	timeout := time.After(2 * time.Second)
	for {
		select {
		case m, ok := <-ch:
			if !ok {
				return got
			}
			got = append(got, m)
		case <-timeout:
			t.Fatal("subscriber channel was not closed in time")
		}
	}
}

func TestBrokerDeliversToEverySubscriber(t *testing.T) {
	b := NewBroker()
	first := b.Subscribe()
	second := b.Subscribe()

	b.Publish("a")
	b.Publish("b")
	b.Close()

	want := []string{"a", "b"}
	if got := collect(t, first); !slices.Equal(got, want) {
		t.Errorf("first subscriber got %v, want %v", got, want)
	}
	if got := collect(t, second); !slices.Equal(got, want) {
		t.Errorf("second subscriber got %v, want %v", got, want)
	}
}

func TestBrokerPublishAfterClose(t *testing.T) {
	b := NewBroker()
	sub := b.Subscribe()
	b.Close()
	b.Publish("late")
	if got := collect(t, sub); len(got) != 0 {
		t.Errorf("subscriber got %v after Close, want nothing", got)
	}
}
