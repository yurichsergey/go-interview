//go:build solution

package exercise

import "encoding/json"

// User is a user record as it appears in JSON. The Email field is left out of the
// JSON when it is empty.
type User struct {
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
	Age   int    `json:"age"`
}

// EncodeUser returns u as JSON.
func EncodeUser(u User) ([]byte, error) {
	return json.Marshal(u)
}

// DecodeUser reads a User from JSON.
func DecodeUser(b []byte) (User, error) {
	var u User
	err := json.Unmarshal(b, &u)
	return u, err
}
