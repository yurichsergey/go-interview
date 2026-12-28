package main

import (
	"bufio"
	"fmt"
	"strings"
)

func main() {
	s := bufio.NewScanner(strings.NewReader("one two\nthree"))
	s.Split(bufio.ScanWords)

	n := 0
	for s.Scan() {
		n++
		fmt.Print(s.Text(), ";")
	}
	fmt.Println(n)
}
