package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	var v map[string]any
	json.Unmarshal([]byte(`{"n": 1, "s": "x", "ok": true}`), &v)

	fmt.Printf("%T %v\n", v["n"], v["n"])
	fmt.Println(len(v))
}
