package main

import (
	"context"
	"fmt"
)

func main() {
	ctx := context.Background()
	deadline, ok := ctx.Deadline()

	fmt.Println(ctx.Err())
	fmt.Println(ctx.Done() == nil)
	fmt.Println(deadline.IsZero(), ok)
}
