package main

import "fmt"

func work(name string) {
	for i := range 3 {
		defer fmt.Println(name, i)
	}
	fmt.Println(name, "body done")
}

func main() {
	work("a")
	work("b")
}
