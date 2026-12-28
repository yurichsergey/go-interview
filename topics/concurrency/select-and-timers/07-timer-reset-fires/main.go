package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.NewTimer(time.Hour)
	t.Stop()

	t.Reset(time.Millisecond)
	<-t.C
	fmt.Println("fired")
}
