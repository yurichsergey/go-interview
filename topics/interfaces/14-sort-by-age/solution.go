//go:build solution

package exercise

import "sort"

// Person is a name with an age.
type Person struct {
	Name string
	Age  int
}

// ByAge sorts people by age. It implements sort.Interface.
type ByAge []Person

// Len returns the number of people.
func (a ByAge) Len() int {
	return len(a)
}

// Less reports whether person i is younger than person j.
func (a ByAge) Less(i, j int) bool {
	return a[i].Age < a[j].Age
}

// Swap swaps the people at positions i and j.
func (a ByAge) Swap(i, j int) {
	a[i], a[j] = a[j], a[i]
}

// SortByAge sorts people in place, youngest first. Use sort.Sort with ByAge.
func SortByAge(people []Person) {
	sort.Sort(ByAge(people))
}
