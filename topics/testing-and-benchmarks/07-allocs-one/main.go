package main

import (
	"fmt"
	"testing"
)

var sink []int

func main() {
	n := testing.AllocsPerRun(100, func() {
		sink = make([]int, 8)
	})
	fmt.Println(n)
}
