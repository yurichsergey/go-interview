//go:build solution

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
	return &Account{id: id, balance: balance}
}

// Balance returns the balance of the account.
func (a *Account) Balance() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

// Transfer moves amount from one account to another. It returns false, and
// changes nothing, if from does not have enough money. from and to must be
// different accounts. Transfers in opposite directions can run at the same
// time, so the locks must be taken in a fixed order.
func Transfer(from, to *Account, amount int) bool {
	first, second := from, to
	if to.id < from.id {
		first, second = to, from
	}
	first.mu.Lock()
	defer first.mu.Unlock()
	second.mu.Lock()
	defer second.mu.Unlock()

	if from.balance < amount {
		return false
	}
	from.balance -= amount
	to.balance += amount
	return true
}
