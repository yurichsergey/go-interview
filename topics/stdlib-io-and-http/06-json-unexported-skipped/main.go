package main

import (
	"encoding/json"
	"fmt"
)

type Secret struct {
	Public  string
	private string
}

func main() {
	b, _ := json.Marshal(Secret{"a", "b"})
	fmt.Println(string(b))
}
