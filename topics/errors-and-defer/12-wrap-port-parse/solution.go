//go:build solution

package exercise

import (
	"errors"
	"fmt"
	"strconv"
)

// ErrPortRange is returned when a port is not between 1 and 65535.
var ErrPortRange = errors.New("port out of range")

// ParsePort parses s as a TCP port number, which must be between 1 and 65535.
// If s is not a number, the error wraps the strconv error, so errors.Is(err,
// strconv.ErrSyntax) works. If the number is out of range, the error wraps
// ErrPortRange. Both messages include the input.
func ParsePort(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse port %q: %w", s, err)
	}
	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("port %d: %w", n, ErrPortRange)
	}
	return n, nil
}
