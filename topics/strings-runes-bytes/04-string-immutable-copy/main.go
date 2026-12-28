package main

import "fmt"

func main() {
	s := "hello"
	b := []byte(s)
	b[0] = 'J'
	fmt.Println(s, string(b))

	r := []rune("héllo")
	r[1] = 'e'
	fmt.Println(string(r), len(string(r)))
}
