package main

import (
	"fmt"
	"time"
)

func main() {
	slow := time.After(time.Hour)
	fast := make(chan string, 1)
	fast <- "fast"

	select {
	case s := <-fast:
		fmt.Println(s)
	case <-slow:
		fmt.Println("slow")
	}
}
