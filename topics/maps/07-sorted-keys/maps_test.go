package exercise

import (
	"reflect"
	"testing"
)

func TestSortedKeys(t *testing.T) {
	tests := []struct {
		name string
		in   map[string]int
		want []string
	}{
		{"nil", nil, []string{}},
		{"empty", map[string]int{}, []string{}},
		{"one", map[string]int{"x": 1}, []string{"x"}},
		{"unsorted", map[string]int{"pear": 1, "apple": 2, "fig": 3}, []string{"apple", "fig", "pear"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SortedKeys(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SortedKeys(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
