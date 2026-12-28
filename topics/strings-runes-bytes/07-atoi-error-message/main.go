package main

import (
	"fmt"
	"strconv"
)

func main() {
	n, err := strconv.Atoi("12a")
	fmt.Println(n, err)

	_, err = strconv.Atoi("99999999999999999999")
	fmt.Println(err)
}
