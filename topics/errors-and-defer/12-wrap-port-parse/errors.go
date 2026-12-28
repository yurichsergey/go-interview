//go:build !solution

package exercise

import "errors"

// ErrPortRange is returned when a port is not between 1 and 65535.
var ErrPortRange = errors.New("port out of range")

// ParsePort parses s as a TCP port number, which must be between 1 and 65535.
// If s is not a number, the error wraps the strconv error, so errors.Is(err,
// strconv.ErrSyntax) works. If the number is out of range, the error wraps
// ErrPortRange. Both messages include the input.
func ParsePort(s string) (int, error) {
	// TODO: implement
	return 0, nil
}
