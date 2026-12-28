package exercise

import "testing"

func TestCanFinish(t *testing.T) {
	tests := []struct {
		name   string
		n      int
		prereq [][2]int
		want   bool
	}{
		{"chain", 2, [][2]int{{1, 0}}, true},
		{"cycle", 2, [][2]int{{1, 0}, {0, 1}}, false},
		{"no prerequisites", 3, nil, true},
		{"longer chain", 4, [][2]int{{1, 0}, {2, 1}, {3, 2}}, true},
		{"self loop", 1, [][2]int{{0, 0}}, false},
		{"cycle with a tail", 4, [][2]int{{1, 0}, {2, 1}, {1, 2}, {3, 2}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CanFinish(tt.n, tt.prereq); got != tt.want {
				t.Errorf("CanFinish(%d, %v) = %v, want %v", tt.n, tt.prereq, got, tt.want)
			}
		})
	}
}
