package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func main() {
	past := time.Now().Add(-time.Second)
	ctx, cancel := context.WithDeadline(context.Background(), past)
	defer cancel()

	fmt.Println(ctx.Err())
	fmt.Println(errors.Is(ctx.Err(), context.DeadlineExceeded))
	fmt.Println(ctx.Err() == context.Canceled)
}
