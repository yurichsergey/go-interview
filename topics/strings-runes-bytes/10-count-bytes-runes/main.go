package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	s := "日本語"
	fmt.Println(len(s), utf8.RuneCountInString(s), len([]rune(s)))
	fmt.Println(strings.Count(s, ""), strings.Index(s, "語"))
}
