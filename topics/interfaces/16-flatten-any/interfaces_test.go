package exercise

import (
	"reflect"
	"testing"
)

func TestFlatten(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want []int
	}{
		{"nil", nil, nil},
		{"single int", 7, []int{7}},
		{"string is ignored", "x", nil},
		{"empty list", []any{}, nil},
		{"flat list", []any{1, 2, 3}, []int{1, 2, 3}},
		{"mixed types", []any{1, "x", 2.5, true, 3}, []int{1, 3}},
		{
			"nested",
			[]any{1, []any{2, "x", []any{3}}, 4.5},
			[]int{1, 2, 3},
		},
		{"only nested empty", []any{[]any{}, []any{[]any{}}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Flatten(tt.in); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Flatten(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
