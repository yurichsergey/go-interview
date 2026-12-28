package exercise

import "testing"

func TestMinDistance(t *testing.T) {
	tests := []struct {
		name, w1, w2 string
		want         int
	}{
		{"classic", "horse", "ros", 3},
		{"longer", "intention", "execution", 5},
		{"insert all", "", "abc", 3},
		{"delete all", "abc", "", 3},
		{"same", "a", "a", 0},
		{"one replace", "cat", "cut", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MinDistance(tt.w1, tt.w2); got != tt.want {
				t.Errorf("MinDistance(%q, %q) = %d, want %d", tt.w1, tt.w2, got, tt.want)
			}
		})
	}
}
