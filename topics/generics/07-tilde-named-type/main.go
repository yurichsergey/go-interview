package main

import "fmt"

type Celsius float64

type Float interface {
	~float32 | ~float64
}

func Average[T Float](xs []T) T {
	var sum T
	for _, x := range xs {
		sum += x
	}
	return sum / T(len(xs))
}

func main() {
	temps := []Celsius{20, 25, 30}
	avg := Average(temps)
	fmt.Printf("%.1f %T\n", avg, avg)
	fmt.Println(Average([]float32{1, 2}))
}
