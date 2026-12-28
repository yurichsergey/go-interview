package exercise

import (
	"testing"
	"time"
)

func TestDaysBetween(t *testing.T) {
	day := func(y int, m time.Month, d, hour int) time.Time {
		return time.Date(y, m, d, hour, 0, 0, 0, time.UTC)
	}
	tests := []struct {
		name string
		a, b time.Time
		want int
	}{
		{"same day", day(2024, 3, 1, 10), day(2024, 3, 1, 8), 0},
		{"nine days", day(2024, 3, 1, 10), day(2024, 3, 10, 8), 9},
		{"backwards", day(2024, 3, 10, 0), day(2024, 3, 1, 0), -9},
		{"across leap day", day(2024, 2, 28, 23), day(2024, 3, 1, 1), 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DaysBetween(tt.a, tt.b); got != tt.want {
				t.Errorf("DaysBetween(%v, %v) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
