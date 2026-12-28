package main

import "fmt"

func bump(a [3]int) {
	a[0]++
}

func bumpPtr(a *[3]int) {
	a[0]++
}

func main() {
	arr := [3]int{1, 2, 3}
	bump(arr)
	fmt.Println(arr[0])

	bumpPtr(&arr)
	fmt.Println(arr[0])

	p := &arr
	p[1] = 20
	fmt.Println(arr)
}
