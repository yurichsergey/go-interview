package main

import (
	"encoding/json"
	"fmt"
)

type Config struct {
	Name string
	Port int
}

func main() {
	var c Config
	json.Unmarshal([]byte(`{"NAME":"api","port":8080,"extra":1}`), &c)
	fmt.Printf("%+v\n", c)
}
