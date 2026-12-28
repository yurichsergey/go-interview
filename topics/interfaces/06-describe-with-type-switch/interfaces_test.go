package exercise

import "testing"

func TestDescribe(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want string
	}{
		{"nil", nil, "nil"},
		{"int", 3, "int: 3"},
		{"negative int", -7, "int: -7"},
		{"string", "go", `string: "go"`},
		{"empty string", "", `string: ""`},
		{"int slice", []int{1, 2, 3}, "[]int with 3 elements"},
		{"empty int slice", []int{}, "[]int with 0 elements"},
		{"float", 2.5, "other"},
		{"string slice", []string{"a"}, "other"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Describe(tt.in); got != tt.want {
				t.Errorf("Describe(%v) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
