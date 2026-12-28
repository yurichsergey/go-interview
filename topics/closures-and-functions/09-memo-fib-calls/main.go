package main

import "fmt"

var calls int

func fib(n int, memo map[int]int) int {
	calls++
	if n < 2 {
		return n
	}
	if v, ok := memo[n]; ok {
		return v
	}
	v := fib(n-1, memo) + fib(n-2, memo)
	memo[n] = v
	return v
}

func main() {
	memo := map[int]int{}
	fmt.Println(fib(30, memo), calls)

	calls = 0
	fmt.Println(fib(30, memo), calls)
}
