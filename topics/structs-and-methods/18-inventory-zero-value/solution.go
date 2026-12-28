//go:build solution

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
	if qty <= 0 {
		return
	}
	if inv.counts == nil {
		inv.counts = make(map[string]int)
	}
	inv.counts[name] += qty
}

// Remove takes qty of name out of the stock. If there is not enough, it returns
// ErrNotEnough and changes nothing. A qty of 0 or less does nothing and returns nil.
func (inv *Inventory) Remove(name string, qty int) error {
	if qty <= 0 {
		return nil
	}
	if inv.counts[name] < qty {
		return ErrNotEnough
	}
	inv.counts[name] -= qty
	return nil
}

// Count returns how many of name are in stock. It returns 0 for unknown names.
func (inv Inventory) Count(name string) int {
	return inv.counts[name]
}
