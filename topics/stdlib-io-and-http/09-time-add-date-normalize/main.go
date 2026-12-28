package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Date(2024, time.January, 31, 0, 0, 0, 0, time.UTC)
	fmt.Println(t.AddDate(0, 1, 0).Format("2006-01-02"))
	fmt.Println(t.AddDate(0, 0, 30).Format("2006-01-02"))
}
