package exercise

import (
	"reflect"
	"testing"
)

func TestMerge(t *testing.T) {
	tests := []struct {
		name string
		a, b map[string]int
		want map[string]int
	}{
		{"nil and nil", nil, nil, map[string]int{}},
		{"b overrides a", map[string]int{"x": 1, "y": 2}, map[string]int{"y": 20, "z": 3},
			map[string]int{"x": 1, "y": 20, "z": 3}},
		{"one side nil", nil, map[string]int{"k": 1}, map[string]int{"k": 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Merge(tt.a, tt.b)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Merge(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestMergeDoesNotChangeInputs(t *testing.T) {
	a := map[string]int{"x": 1}
	b := map[string]int{"x": 2}
	Merge(a, b)
	if !reflect.DeepEqual(a, map[string]int{"x": 1}) || !reflect.DeepEqual(b, map[string]int{"x": 2}) {
		t.Error("Merge changed one of its inputs")
	}
}

func TestMergeReturnsNewMap(t *testing.T) {
	a := map[string]int{"x": 1}
	got := Merge(a, nil)
	if got == nil {
		t.Fatal("Merge returned nil, want a map")
	}
	got["new"] = 1
	if _, ok := a["new"]; ok {
		t.Error("the result shares storage with a, want a new map")
	}
}
