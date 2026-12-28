package main

import (
	"fmt"
	"time"
)

func main() {
	done := make(chan string)
	time.AfterFunc(time.Millisecond, func() {
		done <- "callback"
	})
	fmt.Println(<-done)
}
