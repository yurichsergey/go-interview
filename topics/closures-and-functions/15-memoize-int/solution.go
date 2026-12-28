//go:build solution

package exercise

// Memoize returns a function that gives the same results as f, but calls f at most
// once for each argument. Later calls with the same argument return the saved result.
func Memoize(f func(int) int) func(int) int {
	cache := make(map[int]int)
	seen := make(map[int]bool)
	return func(n int) int {
		if seen[n] {
			return cache[n]
		}
		v := f(n)
		cache[n] = v
		seen[n] = true
		return v
	}
}
