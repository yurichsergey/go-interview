package exercise

import (
	"reflect"
	"testing"
)

// setOf builds a set from the given values.
func setOf(xs ...int) map[int]struct{} {
	s := make(map[int]struct{}, len(xs))
	for _, x := range xs {
		s[x] = struct{}{}
	}
	return s
}

func TestSetOperations(t *testing.T) {
	a := setOf(1, 2, 3)
	b := setOf(2, 3, 4)

	if got, want := Union(a, b), setOf(1, 2, 3, 4); !reflect.DeepEqual(got, want) {
		t.Errorf("Union = %v, want %v", got, want)
	}
	if got, want := Intersect(a, b), setOf(2, 3); !reflect.DeepEqual(got, want) {
		t.Errorf("Intersect = %v, want %v", got, want)
	}
	if got, want := Diff(a, b), setOf(1); !reflect.DeepEqual(got, want) {
		t.Errorf("Diff = %v, want %v", got, want)
	}

	if !reflect.DeepEqual(a, setOf(1, 2, 3)) || !reflect.DeepEqual(b, setOf(2, 3, 4)) {
		t.Error("an operation changed one of its inputs")
	}
}

func TestSetOperationsWithNil(t *testing.T) {
	a := setOf(1)

	if got, want := Union(nil, a), setOf(1); !reflect.DeepEqual(got, want) {
		t.Errorf("Union(nil, a) = %v, want %v", got, want)
	}
	if got, want := Intersect(nil, a), setOf(); !reflect.DeepEqual(got, want) {
		t.Errorf("Intersect(nil, a) = %v, want %v", got, want)
	}
	if got, want := Diff(nil, a), setOf(); !reflect.DeepEqual(got, want) {
		t.Errorf("Diff(nil, a) = %v, want %v", got, want)
	}
}
