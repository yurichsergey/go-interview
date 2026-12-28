package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
	Age   int    `json:"-"`
	admin bool
}

func main() {
	b, _ := json.Marshal(User{Name: "ann", Age: 30, admin: true})
	fmt.Println(string(b))
}
