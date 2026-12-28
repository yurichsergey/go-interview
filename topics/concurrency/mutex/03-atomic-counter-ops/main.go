package main

import (
	"fmt"
	"sync/atomic"
)

func main() {
	var n atomic.Int64

	fmt.Println(n.Add(5))
	fmt.Println(n.CompareAndSwap(4, 10))
	fmt.Println(n.CompareAndSwap(5, 10))
	fmt.Println(n.Load())
}
