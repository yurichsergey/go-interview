package main

import (
	"fmt"
	"unsafe"
)

func main() {
	fmt.Println(unsafe.Sizeof(""), unsafe.Sizeof([]int{}), unsafe.Sizeof(map[int]int{}))

	var e any
	fmt.Println(unsafe.Sizeof(e), unsafe.Sizeof(new(int)))

	fmt.Println(unsafe.Sizeof(int32(0)), unsafe.Sizeof(struct{}{}))
}
