//go:build !solution

package exercise

// RunWithLimit runs the tasks concurrently, but never more than limit of them
// at the same time. It returns after every task has finished. limit is at
// least 1.
func RunWithLimit(tasks []func(), limit int) {
	// TODO: implement
}
