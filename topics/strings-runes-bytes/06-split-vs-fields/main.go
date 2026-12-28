package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Printf("%q\n", strings.Split("a,,b", ","))
	fmt.Printf("%q\n", strings.Fields("  a  b \n c "))
	fmt.Printf("%q\n", strings.Split("", ","))
	fmt.Println(len(strings.Split("", ",")), len(strings.Fields("")))
}
