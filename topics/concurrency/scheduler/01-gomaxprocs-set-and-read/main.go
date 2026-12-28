package main

import (
	"fmt"
	"runtime"
)

func main() {
	old := runtime.GOMAXPROCS(2)
	fmt.Println(runtime.GOMAXPROCS(0))

	runtime.GOMAXPROCS(old)
	fmt.Println(runtime.GOMAXPROCS(0) == old)
}
