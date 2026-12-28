package exercise

import (
	"fmt"
	"slices"
	"testing"
)

// bruteForce builds the power set with bitmasks. It is the reference answer.
func bruteForce(nums []int) [][]int {
	var out [][]int
	for mask := 0; mask < 1<<len(nums); mask++ {
		var sub []int
		for i, v := range nums {
			if mask&(1<<i) != 0 {
				sub = append(sub, v)
			}
		}
		out = append(out, sub)
	}
	return out
}

// keys turns each subset into a string and sorts them, so two lists can be
// compared regardless of order.
func keys(subsets [][]int) []string {
	out := make([]string, 0, len(subsets))
	for _, s := range subsets {
		out = append(out, fmt.Sprint(s))
	}
	slices.Sort(out)
	return out
}

func TestSubsets(t *testing.T) {
	tests := []struct {
		name string
		in   []int
	}{
		{"empty input", nil},
		{"one element", []int{1}},
		{"two elements", []int{1, 2}},
		{"three elements", []int{1, 2, 3}},
		{"four elements", []int{4, 5, 6, 7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := keys(Subsets(tt.in))
			want := keys(bruteForce(tt.in))
			if !slices.Equal(got, want) {
				t.Errorf("Subsets(%v)\n got: %v\nwant: %v", tt.in, got, want)
			}
		})
	}
}
