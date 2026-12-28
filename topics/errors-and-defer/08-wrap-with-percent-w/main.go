package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

func find(id int) error {
	return fmt.Errorf("find user %d: %w", id, ErrNotFound)
}

func main() {
	err := find(7)
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrNotFound))
	fmt.Println(errors.Unwrap(err) == ErrNotFound)
	fmt.Println(errors.Unwrap(errors.Unwrap(err)))
}
