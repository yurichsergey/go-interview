package exercise

import "testing"

func TestMinOfOneValue(t *testing.T) {
	if got := MinOf(5); got != 5 {
		t.Errorf("MinOf(5) = %d, want 5", got)
	}
}

func TestMinOfSeveral(t *testing.T) {
	tests := []struct {
		name string
		args []int
		want int
	}{
		{"first is smallest", []int{1, 4, 9}, 1},
		{"last is smallest", []int{9, 4, 1}, 1},
		{"middle is smallest", []int{4, -2, 9}, -2},
		{"all equal", []int{3, 3, 3}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MinOf(tt.args[0], tt.args[1:]...)
			if got != tt.want {
				t.Errorf("MinOf(%v) = %d, want %d", tt.args, got, tt.want)
			}
		})
	}
}
