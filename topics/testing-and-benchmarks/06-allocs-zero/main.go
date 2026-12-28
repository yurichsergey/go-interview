package main

import (
	"fmt"
	"testing"
)

var sink int

func main() {
	n := testing.AllocsPerRun(100, func() {
		sink += 3
	})
	fmt.Println(n)
}
