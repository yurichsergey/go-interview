//go:build solution

package exercise

import "strings"

// Lines returns a channel that sends each line of s, without its "\n", and
// then closes the channel. A trailing "\n" does not add an extra empty line.
// The empty string has no lines. Lines returns immediately, and the lines are
// sent from a goroutine.
//
// Example: "a\nb\n" sends "a" and then "b". "a\n\nb" sends "a", "", "b".
func Lines(s string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		if s == "" {
			return
		}
		for _, line := range strings.Split(strings.TrimSuffix(s, "\n"), "\n") {
			out <- line
		}
	}()
	return out
}
