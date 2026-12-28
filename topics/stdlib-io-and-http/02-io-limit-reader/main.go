package main

import (
	"fmt"
	"io"
	"strings"
)

func main() {
	r := io.LimitReader(strings.NewReader("abcdef"), 3)
	b, err := io.ReadAll(r)
	fmt.Println(string(b), err)
}
