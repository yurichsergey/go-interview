package main

import (
	"fmt"
	"sync"
)

func main() {
	calls := 0
	load := sync.OnceValue(func() int {
		calls++
		fmt.Println("computing")
		return 42
	})

	fmt.Println(load())
	fmt.Println(load())
	fmt.Println("calls:", calls)
}
