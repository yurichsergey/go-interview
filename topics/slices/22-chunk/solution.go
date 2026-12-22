//go:build solution

package exercise

// Chunk splits s into consecutive chunks of at most n elements.
// Every chunk except possibly the last has exactly n elements.
// Each chunk must have cap == len, so appending to one chunk can never
// overwrite the elements of the next chunk. n is greater than 0.
// For example, Chunk([1 2 3 4 5], 2) returns [[1 2] [3 4] [5]].
func Chunk(s []int, n int) [][]int {
	var chunks [][]int
	for start := 0; start < len(s); start += n {
		end := min(start+n, len(s))
		chunks = append(chunks, s[start:end:end])
	}
	return chunks
}
