package exercise

import "testing"

// parse turns rows of text into a grid. Each test gets its own copy, so a solution
// that changes its input cannot affect the other cases.
func parse(rows ...string) [][]byte {
	grid := make([][]byte, len(rows))
	for i, r := range rows {
		grid[i] = []byte(r)
	}
	return grid
}

func TestNumIslands(t *testing.T) {
	tests := []struct {
		name string
		grid [][]byte
		want int
	}{
		{"one island", parse("11110", "11010", "11000", "00000"), 1},
		{"three islands", parse("11000", "11000", "00100", "00011"), 3},
		{"all water", parse("000", "000"), 0},
		{"all land", parse("11", "11"), 1},
		{"diagonal does not join", parse("10", "01"), 2},
		{"empty", nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NumIslands(tt.grid); got != tt.want {
				t.Errorf("NumIslands() = %d, want %d", got, tt.want)
			}
		})
	}
}
