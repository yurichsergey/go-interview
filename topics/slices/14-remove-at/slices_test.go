package exercise

import (
	"slices"
	"testing"
)

func TestRemoveAt(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		i    int
		want []int
	}{
		{"first", []int{1, 2, 3, 4}, 0, []int{2, 3, 4}},
		{"middle", []int{1, 2, 3, 4}, 1, []int{1, 3, 4}},
		{"last", []int{1, 2, 3, 4}, 3, []int{1, 2, 3}},
		{"only element", []int{9}, 0, []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RemoveAt(tt.in, tt.i)
			if !slices.Equal(got, tt.want) {
				t.Errorf("RemoveAt(%v, %d) = %v, want %v", tt.in, tt.i, got, tt.want)
			}
		})
	}
}

func TestRemoveAtUnordered(t *testing.T) {
	got := RemoveAtUnordered([]int{1, 2, 3, 4}, 0)
	want := []int{4, 2, 3}
	if !slices.Equal(got, want) {
		t.Errorf("RemoveAtUnordered([1 2 3 4], 0) = %v, want %v", got, want)
	}

	got = RemoveAtUnordered([]int{1, 2, 3, 4}, 3)
	want = []int{1, 2, 3}
	if !slices.Equal(got, want) {
		t.Errorf("RemoveAtUnordered([1 2 3 4], 3) = %v, want %v", got, want)
	}
}
