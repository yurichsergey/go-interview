//go:build solution

package exercise

import "slices"

// Team is a named group of members.
type Team struct {
	Name    string
	Members []string
}

// Clone returns a copy of t. The copy has its own Members, so changing an element
// of the copy, or appending to it, does not change t.
func (t Team) Clone() Team {
	t.Members = slices.Clone(t.Members)
	return t
}
