package main

import "fmt"

func main() {
	var msg string
	done := make(chan bool)

	go func() {
		msg = "hello"
		done <- true
	}()

	<-done
	fmt.Println(msg)
}
