//go:build !solution

package exercise

import "errors"

// ErrNotEnough is returned when Remove asks for more stock than there is.
var ErrNotEnough = errors.New("not enough stock")

// Inventory counts items by name. The zero value is an empty inventory, ready to use.
type Inventory struct {
	counts map[string]int
}

// Add adds qty of name to the stock. A qty of 0 or less does nothing.
func (inv *Inventory) Add(name string, qty int) {
	// TODO: implement
}

// Remove takes qty of name out of the stock. If there is not enough, it returns
// ErrNotEnough and changes nothing. A qty of 0 or less does nothing and returns nil.
func (inv *Inventory) Remove(name string, qty int) error {
	// TODO: implement
	return nil
}

// Count returns how many of name are in stock. It returns 0 for unknown names.
func (inv Inventory) Count(name string) int {
	// TODO: implement
	return 0
}
