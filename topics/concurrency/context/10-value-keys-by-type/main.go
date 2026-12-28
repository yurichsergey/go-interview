package main

import (
	"context"
	"fmt"
)

type key string

func main() {
	ctx := context.WithValue(context.Background(), key("user"), "ann")
	child := context.WithValue(ctx, key("role"), "admin")

	fmt.Println(child.Value(key("user")))
	fmt.Println(child.Value(key("role")))
	fmt.Println(child.Value("user"))
}
