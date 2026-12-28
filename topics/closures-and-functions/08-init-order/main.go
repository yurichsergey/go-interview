package main

import "fmt"

var first = trace("var first")

var second = trace("var second")

func trace(s string) string {
	fmt.Println("init:", s)
	return s
}

func init() {
	fmt.Println("init func 1")
}

func init() {
	fmt.Println("init func 2")
}

func main() {
	fmt.Println("main")
}
