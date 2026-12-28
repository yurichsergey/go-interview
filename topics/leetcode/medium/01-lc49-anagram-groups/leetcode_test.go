package exercise

import (
	"reflect"
	"testing"
)

func TestGroupAnagrams(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want [][]string
	}{
		{"nil", nil, [][]string{}},
		{"empty", []string{}, [][]string{}},
		{"single", []string{"x"}, [][]string{{"x"}}},
		{"no anagrams", []string{"go", "is"}, [][]string{{"go"}, {"is"}}},
		{"basic", []string{"eat", "tea", "tan", "ate", "nat", "bat"},
			[][]string{{"eat", "tea", "ate"}, {"tan", "nat"}, {"bat"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GroupAnagrams(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GroupAnagrams(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
