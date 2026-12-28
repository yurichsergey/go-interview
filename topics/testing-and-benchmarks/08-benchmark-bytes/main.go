package main

import (
	"fmt"
	"testing"
)

func main() {
	r := testing.Benchmark(func(b *testing.B) {
		b.SetBytes(1024)
		for range b.N {
		}
	})
	fmt.Println(r.Bytes, r.N > 0)
}
