package main

import (
	"fmt"
	"sync/atomic"
)

func main() {
	var v atomic.Value
	v.Store("config-1")

	defer func() { fmt.Println("recovered:", recover()) }()

	v.Store(42)
	fmt.Println("stored")
}
