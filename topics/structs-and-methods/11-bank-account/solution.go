//go:build solution

package exercise

import "errors"

// ErrInsufficientFunds is returned when a withdrawal is larger than the balance.
var ErrInsufficientFunds = errors.New("insufficient funds")

// Account holds money in cents. The zero value is an empty account, ready to use.
type Account struct {
	balance int64
}

// Deposit adds amount cents to the account. An amount of 0 or less is ignored.
func (a *Account) Deposit(amount int64) {
	if amount <= 0 {
		return
	}
	a.balance += amount
}

// Withdraw takes amount cents out of the account. If the balance is too low, it
// returns ErrInsufficientFunds and changes nothing. An amount of 0 or less is
// ignored and returns nil.
func (a *Account) Withdraw(amount int64) error {
	if amount <= 0 {
		return nil
	}
	if amount > a.balance {
		return ErrInsufficientFunds
	}
	a.balance -= amount
	return nil
}

// Balance returns the current balance in cents.
func (a Account) Balance() int64 {
	return a.balance
}
