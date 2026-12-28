package main

import (
	"context"
	"fmt"
)

type key string

func main() {
	base := context.WithValue(context.Background(), key("user"), "ann")
	parent, cancel := context.WithCancel(base)
	detached := context.WithoutCancel(parent)

	cancel()

	fmt.Println("parent:", parent.Err())
	fmt.Println("detached:", detached.Err(), detached.Value(key("user")))
	fmt.Println("detached done is nil:", detached.Done() == nil)
}
