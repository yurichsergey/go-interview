package exercise

import "testing"

func TestParallelCount(t *testing.T) {
	longer := func(s string) bool { return len(s) > 3 }

	// Matches: rust, python, java, haskell.
	words := []string{"go", "rust", "python", "c", "java", "zig", "haskell"}

	tests := []struct {
		name    string
		words   []string
		workers int
		want    int
	}{
		{"no words", nil, 2, 0},
		{"one worker", words, 1, 4},
		{"several workers", words, 3, 4},
		{"more workers than words", words, 20, 4},
		{"nothing matches", []string{"a", "b"}, 2, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParallelCount(tt.words, longer, tt.workers); got != tt.want {
				t.Errorf("ParallelCount(%d words, %d workers) = %d, want %d",
					len(tt.words), tt.workers, got, tt.want)
			}
		})
	}
}
