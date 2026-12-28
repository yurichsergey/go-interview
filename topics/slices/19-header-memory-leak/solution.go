//go:build solution

package exercise

// Header returns the first n bytes of data as a new slice.
// The result must not share memory with data, and its capacity must equal
// its length, so the large input buffer can be garbage collected.
// Assume 0 <= n <= len(data).
func Header(data []byte, n int) []byte {
	out := make([]byte, n)
	copy(out, data[:n])
	return out
}
