//go:build !solution

package exercise

// User is a user record as it appears in JSON. The Email field is left out of the
// JSON when it is empty.
type User struct {
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
	Age   int    `json:"age"`
}

// EncodeUser returns u as JSON.
func EncodeUser(u User) ([]byte, error) {
	// TODO: implement
	return nil, nil
}

// DecodeUser reads a User from JSON.
func DecodeUser(b []byte) (User, error) {
	// TODO: implement
	return User{}, nil
}
