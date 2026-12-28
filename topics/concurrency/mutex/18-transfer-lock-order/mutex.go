//go:build !solution

package exercise

import "sync"

// Account is a bank account with its own lock. Account values must not be
// copied after they are created.
type Account struct {
	id      int
	mu      sync.Mutex
	balance int
}

// NewAccount returns an account with the given id and starting balance.
func NewAccount(id, balance int) *Account {
	// TODO: implement
	return &Account{}
}

// Balance returns the balance of the account.
func (a *Account) Balance() int {
	// TODO: implement
	return 0
}

// Transfer moves amount from one account to another. It returns false, and
// changes nothing, if from does not have enough money. from and to must be
// different accounts. Transfers in opposite directions can run at the same
// time, so the locks must be taken in a fixed order.
func Transfer(from, to *Account, amount int) bool {
	// TODO: implement
	return false
}
