//go:build solution

package exercise

// LastPtr returns a pointer to the last element of s. Writing through the pointer
// changes s. For an empty slice it returns nil.
func LastPtr(s []int) *int {
	if len(s) == 0 {
		return nil
	}
	return &s[len(s)-1]
}
