package main

import (
	"fmt"
	"sync"
)

type counter struct {
	mu sync.Mutex
	n  int
}

func main() {
	var c counter
	c.mu.Lock()
	copied := c // copies the locked state too

	fmt.Println(copied.mu.TryLock())
	c.mu.Unlock()
	fmt.Println(c.mu.TryLock())
}
