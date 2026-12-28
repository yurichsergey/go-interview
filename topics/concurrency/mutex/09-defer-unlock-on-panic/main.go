package main

import (
	"fmt"
	"sync"
)

func update(mu *sync.Mutex, v *int) {
	mu.Lock()
	defer mu.Unlock()
	*v++
	panic("boom")
}

func main() {
	var mu sync.Mutex
	n := 0

	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		update(&mu, &n)
	}()

	mu.Lock()
	fmt.Println("locked again, n =", n)
	mu.Unlock()
}
