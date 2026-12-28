package exercise

import (
	"testing"
	"time"
)

// fakeClock always returns the same time.
type fakeClock struct{ t time.Time }

func (f fakeClock) Now() time.Time { return f.t }

func TestGreeting(t *testing.T) {
	day := time.Date(2024, time.March, 10, 0, 0, 0, 0, time.UTC)
	at := func(hour, minute int) Clock {
		return fakeClock{day.Add(time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute)}
	}

	tests := []struct {
		name  string
		clock Clock
		want  string
	}{
		{"midnight", at(0, 0), "good morning"},
		{"late morning", at(11, 59), "good morning"},
		{"noon", at(12, 0), "good afternoon"},
		{"late afternoon", at(17, 59), "good afternoon"},
		{"six pm", at(18, 0), "good evening"},
		{"late evening", at(23, 30), "good evening"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Greeting(tt.clock); got != tt.want {
				t.Errorf("Greeting() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRealClock(t *testing.T) {
	var c Clock = RealClock{}
	before := time.Now()
	got := c.Now()
	after := time.Now()
	if got.Before(before) || got.After(after) {
		t.Errorf("Now() = %v, want a time between %v and %v", got, before, after)
	}
}
