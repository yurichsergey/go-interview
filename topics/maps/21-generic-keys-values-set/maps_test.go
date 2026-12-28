package exercise

import (
	"reflect"
	"sort"
	"testing"
)

func TestKeysAndValues(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}

	keys := Keys(m)
	sort.Strings(keys)
	if !reflect.DeepEqual(keys, []string{"a", "b", "c"}) {
		t.Errorf("Keys = %v, want [a b c] in some order", keys)
	}

	vals := Values(m)
	sort.Ints(vals)
	if !reflect.DeepEqual(vals, []int{1, 2, 3}) {
		t.Errorf("Values = %v, want [1 2 3] in some order", vals)
	}

	if got := Keys(map[string]int(nil)); got == nil || len(got) != 0 {
		t.Errorf("Keys(nil) = %v, want an empty non-nil slice", got)
	}
	if got := Values(map[string]int(nil)); got == nil || len(got) != 0 {
		t.Errorf("Values(nil) = %v, want an empty non-nil slice", got)
	}
}

func TestSet(t *testing.T) {
	s := NewSet(1, 2, 2, 3)
	if s.Len() != 3 {
		t.Errorf("Len = %d, want 3", s.Len())
	}
	if !s.Has(2) {
		t.Error("Has(2) = false, want true")
	}
	if s.Has(9) {
		t.Error("Has(9) = true, want false")
	}

	s.Add(9)
	if !s.Has(9) || s.Len() != 4 {
		t.Errorf("after Add(9): Has(9) = %v, Len = %d, want true and 4", s.Has(9), s.Len())
	}

	if n := NewSet[string]().Len(); n != 0 {
		t.Errorf("empty set Len = %d, want 0", n)
	}
}
