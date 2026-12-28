package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	bad := "a\xffb"
	for i, r := range bad {
		fmt.Printf("%d %U\n", i, r)
	}
	fmt.Println(len(bad), utf8.ValidString(bad))
}
