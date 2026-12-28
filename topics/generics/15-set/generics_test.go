package exercise

import "testing"

func TestSetAddAndHas(t *testing.T) {
	s := NewSet[string]()
	s.Add("go")
	if !s.Has("go") {
		t.Error("Has(go) = false after Add(go), want true")
	}
	if s.Has("rust") {
		t.Error("Has(rust) = true, want false")
	}
}

func TestSetLenIgnoresDuplicates(t *testing.T) {
	s := NewSet[int]()
	for _, v := range []int{1, 2, 2, 3, 1} {
		s.Add(v)
	}
	if got := s.Len(); got != 3 {
		t.Errorf("Len() = %d, want 3", got)
	}
}

func TestSetEmpty(t *testing.T) {
	s := NewSet[float64]()
	if s.Len() != 0 {
		t.Errorf("Len() of new set = %d, want 0", s.Len())
	}
	if s.Has(1.5) {
		t.Error("Has(1.5) on empty set = true, want false")
	}
}

func TestSetsAreSeparate(t *testing.T) {
	a := NewSet[int]()
	b := NewSet[int]()
	a.Add(7)
	if b.Has(7) {
		t.Error("a value added to one set appeared in another")
	}
}
