package exercise

import (
	"reflect"
	"testing"
)

func TestWordCount(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want map[string]int
	}{
		{"nil", nil, map[string]int{}},
		{"empty", []string{}, map[string]int{}},
		{"one", []string{"go"}, map[string]int{"go": 1}},
		{"repeats", []string{"a", "b", "a", "c", "a"}, map[string]int{"a": 3, "b": 1, "c": 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := WordCount(tt.in)
			if got == nil {
				t.Fatal("WordCount returned nil, want a non-nil map")
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("WordCount(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
