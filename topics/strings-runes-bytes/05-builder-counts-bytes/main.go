package main

import (
	"fmt"
	"strings"
)

func main() {
	var sb strings.Builder
	sb.WriteString("ab")
	sb.WriteByte('c')
	sb.WriteRune('é')
	fmt.Println(sb.String(), sb.Len())
}
