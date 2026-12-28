package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.EqualFold("Go", "GO"), "apple" < "banana", "Z" < "a")
	fmt.Println(strings.Compare("a", "b"), strings.ToUpper("héllo"))
}
