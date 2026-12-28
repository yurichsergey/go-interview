package main

import (
	"fmt"
	"sync"
)

func main() {
	defer func() { fmt.Println("recovered:", recover()) }()

	var mu sync.Mutex
	fmt.Println("before")
	mu.Unlock()
	fmt.Println("after")
}
