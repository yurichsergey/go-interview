//go:build solution

package exercise

import "fmt"

// TakeTurns runs two goroutines, "ping" and "pong", that take turns for the
// given number of rounds. It returns one entry per turn in order: "ping 1",
// "pong 1", "ping 2", "pong 2", and so on. TakeTurns(0) returns no entries.
func TakeTurns(rounds int) []string {
	var out []string
	ball := make(chan int)
	ack := make(chan struct{})
	done := make(chan struct{})

	go func() {
		for range rounds {
			n := <-ball
			out = append(out, fmt.Sprintf("pong %d", n))
			ack <- struct{}{}
		}
	}()
	go func() {
		defer close(done)
		for i := 1; i <= rounds; i++ {
			out = append(out, fmt.Sprintf("ping %d", i))
			ball <- i
			<-ack
		}
	}()

	<-done
	return out
}
