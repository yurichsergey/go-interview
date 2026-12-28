//go:build solution

package exercise

import (
	"errors"
	"strings"
)

var (
	// ErrEmptyName is returned when the name is empty after trimming spaces.
	ErrEmptyName = errors.New("empty name")
	// ErrBadEmail is returned when the email has no "@" with text on both sides.
	ErrBadEmail = errors.New("bad email")
)

// User is a validated user. Use NewUser to create one.
type User struct {
	Name  string
	Email string
}

// NewUser trims spaces from name and email, then checks them. The name must not
// be empty. The email must have an "@" with some text before and after it. If a
// check fails, NewUser returns the matching error.
func NewUser(name, email string) (*User, error) {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	if name == "" {
		return nil, ErrEmptyName
	}
	at := strings.Index(email, "@")
	if at <= 0 || at == len(email)-1 {
		return nil, ErrBadEmail
	}
	return &User{Name: name, Email: email}, nil
}
