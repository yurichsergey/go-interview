//go:build solution

package exercise

// Memoize returns a function that gives the same results as f, but calls f at most
// once for each key. The first call with a key stores the result, and later calls
// with the same key return the stored result without calling f.
func Memoize[K comparable, V any](f func(K) V) func(K) V {
	cache := make(map[K]V)
	return func(k K) V {
		if v, ok := cache[k]; ok {
			return v
		}
		v := f(k)
		cache[k] = v
		return v
	}
}
