//go:build !solution

package exercise

// Person is a name with an age.
type Person struct {
	Name string
	Age  int
}

// ByAge sorts people by age. It implements sort.Interface.
type ByAge []Person

// Len returns the number of people.
func (a ByAge) Len() int {
	// TODO: implement
	return 0
}

// Less reports whether person i is younger than person j.
func (a ByAge) Less(i, j int) bool {
	// TODO: implement
	return false
}

// Swap swaps the people at positions i and j.
func (a ByAge) Swap(i, j int) {
	// TODO: implement
}

// SortByAge sorts people in place, youngest first. Use sort.Sort with ByAge.
func SortByAge(people []Person) {
	// TODO: implement
}
