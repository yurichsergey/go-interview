package main

import "fmt"

func main() {
	go func() {
		select {} // blocks forever
	}()
	fmt.Println("main starts")
	fmt.Println("main returns")
}
