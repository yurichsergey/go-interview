//go:build !solution

package exercise

// ParallelVowelCounts returns a map from each word to the number of vowels it
// contains (a, e, i, o, u). The counts are computed in goroutines, but the map
// must only be written by one goroutine, because concurrent map writes crash
// the program. For no words it returns an empty, non-nil map.
func ParallelVowelCounts(words []string) map[string]int {
	// TODO: implement
	return nil
}
