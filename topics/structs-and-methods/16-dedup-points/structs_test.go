package exercise

import (
	"slices"
	"testing"
)

func TestEqual(t *testing.T) {
	if !(Point{1, 2}).Equal(Point{1, 2}) {
		t.Error("Point{1 2} should equal Point{1 2}")
	}
	if (Point{1, 2}).Equal(Point{2, 1}) {
		t.Error("Point{1 2} should not equal Point{2 1}")
	}
}

func TestDedup(t *testing.T) {
	tests := []struct {
		name string
		in   []Point
		want []Point
	}{
		{"nil", nil, nil},
		{"no repeats", []Point{{1, 1}, {2, 2}}, []Point{{1, 1}, {2, 2}}},
		{"keeps first", []Point{{1, 1}, {2, 2}, {1, 1}, {3, 3}, {2, 2}}, []Point{{1, 1}, {2, 2}, {3, 3}}},
		{"all same", []Point{{4, 4}, {4, 4}, {4, 4}}, []Point{{4, 4}}},
		{"order kept", []Point{{3, 0}, {1, 0}, {2, 0}}, []Point{{3, 0}, {1, 0}, {2, 0}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Dedup(tt.in); !slices.Equal(got, tt.want) {
				t.Errorf("Dedup(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
