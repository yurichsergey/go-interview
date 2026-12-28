package exercise

import (
	"reflect"
	"testing"
)

func TestSumGroups(t *testing.T) {
	tests := []struct {
		name   string
		groups [][]int
		want   []int
	}{
		{"no groups", nil, []int{}},
		{"one empty group", [][]int{{}}, []int{0}},
		{"several groups", [][]int{{1, 2}, {}, {3}}, []int{3, 0, 3}},
		{"negatives", [][]int{{-1, 1}, {10}}, []int{0, 10}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SumGroups(tt.groups); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SumGroups(%v) = %v, want %v", tt.groups, got, tt.want)
			}
		})
	}
}
