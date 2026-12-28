//go:build solution

package exercise

import (
	"errors"
	"strings"
)

// ErrNotYesNo is returned for input that is not a recognised yes or no value.
var ErrNotYesNo = errors.New("not a yes/no value")

// ParseYesNo reads a yes or no answer. It accepts "yes", "y", "true" and "1" as
// true, and "no", "n", "false" and "0" as false. Spaces around the input are
// ignored, and case does not matter. Anything else returns ErrNotYesNo.
func ParseYesNo(s string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "yes", "y", "true", "1":
		return true, nil
	case "no", "n", "false", "0":
		return false, nil
	}
	return false, ErrNotYesNo
}
