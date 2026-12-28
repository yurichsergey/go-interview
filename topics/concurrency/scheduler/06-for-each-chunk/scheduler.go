//go:build !solution

package exercise

// ForEachChunk calls f once for every item. It splits items into at most
// runtime.GOMAXPROCS(0) chunks and runs each chunk in its own goroutine. It
// returns after every call to f has finished. f may run on several goroutines
// at once. If items is empty, it does nothing.
func ForEachChunk(items []int, f func(int)) {
	// TODO: implement
}
