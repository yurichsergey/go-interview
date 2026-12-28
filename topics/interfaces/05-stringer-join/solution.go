//go:build solution

package exercise

import (
	"fmt"
	"strings"
)

// Join calls String on each item and joins the results with sep.
// For no items it returns "".
func Join(items []fmt.Stringer, sep string) string {
	parts := make([]string, 0, len(items))
	for _, item := range items {
		parts = append(parts, item.String())
	}
	return strings.Join(parts, sep)
}
