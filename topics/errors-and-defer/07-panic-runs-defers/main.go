package main

import "fmt"

func inner() {
	defer fmt.Println("inner defer")
	panic("boom")
}

func outer() {
	defer func() {
		fmt.Println("outer recovered:", recover())
	}()
	defer fmt.Println("outer defer")
	inner()
	fmt.Println("not printed")
}

func main() {
	outer()
	fmt.Println("main continues")
}
