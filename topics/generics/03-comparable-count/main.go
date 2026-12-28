package main

import (
	"fmt"
	"math"
)

func CountUnique[T comparable](xs []T) int {
	seen := make(map[T]struct{})
	for _, x := range xs {
		seen[x] = struct{}{}
	}
	return len(seen)
}

func main() {
	fmt.Println(CountUnique([]string{"a", "b", "a"}))
	fmt.Println(CountUnique([]float64{1, 1.0, 2}))

	type pt struct{ X, Y int }
	fmt.Println(CountUnique([]pt{{1, 2}, {1, 2}, {2, 1}}))

	nan := math.NaN()
	fmt.Println(CountUnique([]float64{nan, nan}))
}
