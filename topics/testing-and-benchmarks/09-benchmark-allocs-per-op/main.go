package main

import (
	"fmt"
	"testing"
)

var sink []int

func main() {
	r := testing.Benchmark(func(b *testing.B) {
		for range b.N {
			sink = make([]int, 8)
		}
	})
	fmt.Println(r.AllocsPerOp())
}
