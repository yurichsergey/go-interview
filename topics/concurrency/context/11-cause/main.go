package main

import (
	"context"
	"errors"
	"fmt"
)

func main() {
	ctx, cancel := context.WithCancelCause(context.Background())

	cancel(errors.New("shutdown requested"))
	fmt.Println("err:", ctx.Err())
	fmt.Println("cause:", context.Cause(ctx))

	cancel(errors.New("second reason"))
	fmt.Println("cause after second cancel:", context.Cause(ctx))
}
