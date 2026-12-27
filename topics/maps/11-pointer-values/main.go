package main

import "fmt"

type Counter struct {
	N int
}

func main() {
	byValue := map[string]Counter{"a": {N: 1}}
	byPtr := map[string]*Counter{"a": {N: 1}}

	v := byValue["a"]
	v.N = 50
	fmt.Println("copy:", v.N)

	p := byPtr["a"]
	p.N = 50

	shared := byPtr
	shared["a"].N++

	fmt.Println(byValue["a"].N, byPtr["a"].N)
}
