package exercise

import (
	"reflect"
	"sort"
	"testing"
)

// Compile-time check: ByAge must satisfy sort.Interface.
var _ sort.Interface = ByAge{}

func TestByAgeInterface(t *testing.T) {
	people := ByAge{{"Ann", 30}, {"Bob", 20}}
	if people.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", people.Len())
	}
	if !people.Less(1, 0) {
		t.Error("Less(1, 0) = false, want true (Bob is younger than Ann)")
	}
	if people.Less(0, 1) {
		t.Error("Less(0, 1) = true, want false")
	}
	people.Swap(0, 1)
	if people[0].Name != "Bob" {
		t.Errorf("after Swap, people[0] = %q, want Bob", people[0].Name)
	}
}

func TestSortByAge(t *testing.T) {
	tests := []struct {
		name   string
		people []Person
		want   []Person
	}{
		{"empty", nil, nil},
		{"one", []Person{{"Ann", 30}}, []Person{{"Ann", 30}}},
		{
			"unsorted",
			[]Person{{"Cy", 41}, {"Ann", 30}, {"Bob", 20}},
			[]Person{{"Bob", 20}, {"Ann", 30}, {"Cy", 41}},
		},
		{
			"already sorted",
			[]Person{{"Bob", 20}, {"Ann", 30}},
			[]Person{{"Bob", 20}, {"Ann", 30}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			SortByAge(tt.people)
			if !reflect.DeepEqual(tt.people, tt.want) {
				t.Errorf("SortByAge() = %v, want %v", tt.people, tt.want)
			}
		})
	}
}
