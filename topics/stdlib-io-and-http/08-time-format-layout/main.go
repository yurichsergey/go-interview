package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Date(2024, time.March, 9, 14, 5, 0, 0, time.UTC)
	fmt.Println(t.Format("2006-01-02 15:04"))
	fmt.Println(t.Format("Jan 2, 2006 at 3:04pm"))
}
