package main

import "fmt"

func main() {
	var fs []func() int
	i := 0
	for ; i < 3; i++ {
		fs = append(fs, func() int { return i })
	}
	for _, f := range fs {
		fmt.Println(f())
	}
	fmt.Println("i =", i)
}
