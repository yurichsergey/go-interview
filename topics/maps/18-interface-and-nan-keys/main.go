package main

import (
	"fmt"
	"math"
)

func main() {
	m := map[any]string{}
	m[1] = "int"
	m["1"] = "string"
	fmt.Println(len(m), m[1], m["1"])

	f := map[float64]int{}
	nan := math.NaN()
	f[nan] = 1
	f[nan] = 2
	_, ok := f[nan]
	fmt.Println(len(f), ok)

	func() {
		defer func() {
			fmt.Println("recovered:", recover())
		}()
		m[[]int{1, 2}] = "slice"
	}()
}
