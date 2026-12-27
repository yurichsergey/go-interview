package exercise

import (
	"reflect"
	"testing"
)

func TestGroupBy(t *testing.T) {
	byLen := func(s string) int { return len(s) }
	sameGroup := func(string) int { return 0 }

	tests := []struct {
		name string
		in   []string
		key  func(string) int
		want map[int][]string
	}{
		{"nil", nil, byLen, map[int][]string{}},
		{"empty", []string{}, byLen, map[int][]string{}},
		{"by length", []string{"go", "is", "fun", "fast", "a"}, byLen,
			map[int][]string{1: {"a"}, 2: {"go", "is"}, 3: {"fun"}, 4: {"fast"}}},
		{"keeps input order", []string{"c", "a", "b"}, sameGroup,
			map[int][]string{0: {"c", "a", "b"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GroupBy(tt.in, tt.key)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GroupBy(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
