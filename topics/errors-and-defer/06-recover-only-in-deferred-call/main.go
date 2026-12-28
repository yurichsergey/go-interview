package main

import "fmt"

func helper() {
	if r := recover(); r != nil {
		fmt.Println("helper recovered:", r)
	}
}

func run() {
	defer helper()
	panic("first")
}

func runIndirect() {
	defer func() {
		helper()
	}()
	panic("second")
}

func main() {
	run()
	fmt.Println("run returned")

	func() {
		defer func() {
			fmt.Println("outer recovered:", recover())
		}()
		runIndirect()
	}()
	fmt.Println("done")
}
