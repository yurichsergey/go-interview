package main

import "fmt"

func main() {
	done := make(chan struct{})
	out := make(chan int)
	stopped := make(chan struct{})

	go func() {
		defer close(stopped)
		for i := 1; ; i++ {
			select {
			case out <- i:
			case <-done:
				fmt.Println("producer stopped")
				return
			}
		}
	}()

	fmt.Println(<-out)
	fmt.Println(<-out)
	close(done)
	<-stopped
}
