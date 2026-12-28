package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.RWMutex

	fmt.Println(mu.TryRLock())
	fmt.Println(mu.TryRLock())
	fmt.Println(mu.TryLock())

	mu.RUnlock()
	mu.RUnlock()
	fmt.Println(mu.TryLock())
	mu.Unlock()
}
