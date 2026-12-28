package main

import (
	"fmt"
	"sync"
)

func main() {
	calls := 0
	p := sync.Pool{
		New: func() any {
			calls++
			return "fresh"
		},
	}

	v := p.Get()
	fmt.Println(v, calls)
}
