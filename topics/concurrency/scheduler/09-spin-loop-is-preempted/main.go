package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"time"
)

func main() {
	runtime.GOMAXPROCS(1)

	var stop atomic.Bool
	go func() {
		for !stop.Load() {
		}
	}()

	time.Sleep(10 * time.Millisecond)
	stop.Store(true)
	fmt.Println("stopped")
}
