package exercise

import (
	"slices"
	"testing"
)

func TestMerge(t *testing.T) {
	tests := []struct {
		name string
		in   [][2]int
		want [][2]int
	}{
		{"classic", [][2]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}, [][2]int{{1, 6}, {8, 10}, {15, 18}}},
		{"touching", [][2]int{{1, 4}, {4, 5}}, [][2]int{{1, 5}}},
		{"unsorted", [][2]int{{8, 10}, {1, 3}, {2, 6}}, [][2]int{{1, 6}, {8, 10}}},
		{"contained", [][2]int{{1, 10}, {2, 3}}, [][2]int{{1, 10}}},
		{"single", [][2]int{{5, 7}}, [][2]int{{5, 7}}},
		{"empty", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Merge(tt.in); !slices.Equal(got, tt.want) {
				t.Errorf("Merge(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestMergeDoesNotChangeInput(t *testing.T) {
	in := [][2]int{{8, 10}, {1, 3}}
	Merge(in)
	if !slices.Equal(in, [][2]int{{8, 10}, {1, 3}}) {
		t.Errorf("Merge changed its input to %v", in)
	}
}
