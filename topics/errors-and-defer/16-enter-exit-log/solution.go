//go:build solution

package exercise

// Enter appends "enter <name>" to *log now, and returns a function that appends
// "exit <name>" to *log when it is called. Use it with defer: the statement
// defer Enter(&log, "f")() runs the enter part now and the exit part when the
// function returns.
func Enter(log *[]string, name string) func() {
	*log = append(*log, "enter "+name)
	return func() {
		*log = append(*log, "exit "+name)
	}
}
