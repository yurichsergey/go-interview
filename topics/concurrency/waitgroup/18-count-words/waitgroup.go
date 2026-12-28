//go:build !solution

package exercise

// CountWords counts the words in texts and returns a map from each word to how
// many times it appears. Words are separated by white space (strings.Fields),
// and the counting is case-sensitive. The texts are split among `workers`
// goroutines (at least 1). Each goroutine counts into its own map, and the
// maps are merged after every goroutine has finished, so no map is written by
// two goroutines at once. For no texts it returns an empty, non-nil map.
func CountWords(texts []string, workers int) map[string]int {
	// TODO: implement
	return nil
}
