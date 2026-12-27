package exercise

import (
	"reflect"
	"testing"
)

func TestTopKFrequent(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
		want []int
	}{
		{"nil", nil, 2, []int{}},
		{"k zero", []int{1, 2}, 0, []int{}},
		{"basic", []int{1, 1, 1, 2, 2, 3}, 2, []int{1, 2}},
		{"tie broken by value", []int{4, 4, 5, 5, 6}, 2, []int{4, 5}},
		{"k larger than distinct", []int{3, 1, 3}, 10, []int{3, 1}},
		{"single", []int{7}, 1, []int{7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TopKFrequent(tt.nums, tt.k)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("TopKFrequent(%v, %d) = %v, want %v", tt.nums, tt.k, got, tt.want)
			}
		})
	}
}
