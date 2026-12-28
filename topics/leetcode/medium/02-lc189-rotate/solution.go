//go:build solution

package exercise

// Rotate rotates s to the right by k positions, in place.
// For example, Rotate([1 2 3 4 5], 2) makes s equal [4 5 1 2 3].
// k can be larger than len(s). An empty slice must not panic.
func Rotate(s []int, k int) {
	if len(s) == 0 {
		return
	}
	k %= len(s)
	reverse(s[:len(s)-k])
	reverse(s[len(s)-k:])
	reverse(s)
}

func reverse(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}
