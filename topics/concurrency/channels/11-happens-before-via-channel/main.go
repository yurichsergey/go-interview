package main

import "fmt"

func main() {
	done := make(chan bool)
	msg := ""

	go func() {
		msg = "hello"
		done <- true
	}()

	<-done
	fmt.Println(msg, len(msg))
}
