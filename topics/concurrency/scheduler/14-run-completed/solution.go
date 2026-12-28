//go:build solution

package exercise

// RunCompleted runs f in a new goroutine and waits for it. It returns true if
// f returned normally, and false if f called runtime.Goexit. Deferred calls in
// f run in both cases. If f panics, the panic is not recovered.
func RunCompleted(f func()) bool {
	completed := make(chan bool)
	go func() {
		ok := false
		defer func() { completed <- ok }()
		f()
		ok = true
	}()
	return <-completed
}
