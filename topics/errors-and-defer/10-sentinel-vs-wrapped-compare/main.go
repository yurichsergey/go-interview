package main

import (
	"errors"
	"fmt"
)

var ErrClosed = errors.New("closed")

func read(wrap bool) error {
	if wrap {
		return fmt.Errorf("read: %w", ErrClosed)
	}
	return ErrClosed
}

func main() {
	fmt.Println(read(false) == ErrClosed)

	err := read(true)
	fmt.Println(err == ErrClosed)
	fmt.Println(errors.Is(err, ErrClosed))
	fmt.Println(err)
}
