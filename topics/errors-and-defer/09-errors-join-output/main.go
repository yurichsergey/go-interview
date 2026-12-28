package main

import (
	"errors"
	"fmt"
)

func main() {
	a := errors.New("disk full")
	b := errors.New("bad input")

	joined := errors.Join(a, nil, b)
	fmt.Println(joined)
	fmt.Println(errors.Is(joined, b))
	fmt.Println(errors.Join(nil, nil) == nil)
}
