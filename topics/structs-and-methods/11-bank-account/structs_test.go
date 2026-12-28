package exercise

import (
	"errors"
	"testing"
)

func TestZeroValueIsEmpty(t *testing.T) {
	var a Account
	if got := a.Balance(); got != 0 {
		t.Errorf("zero Account balance = %d, want 0", got)
	}
}

func TestDepositAndWithdraw(t *testing.T) {
	var a Account
	a.Deposit(500)
	if err := a.Withdraw(200); err != nil {
		t.Fatalf("Withdraw(200) error = %v, want nil", err)
	}
	if got := a.Balance(); got != 300 {
		t.Errorf("Balance() = %d, want 300", got)
	}
}

func TestWithdrawTooMuch(t *testing.T) {
	var a Account
	a.Deposit(100)
	err := a.Withdraw(101)
	if !errors.Is(err, ErrInsufficientFunds) {
		t.Errorf("Withdraw(101) error = %v, want ErrInsufficientFunds", err)
	}
	if got := a.Balance(); got != 100 {
		t.Errorf("failed withdrawal changed the balance to %d, want 100", got)
	}
}

func TestNonPositiveAmountsAreIgnored(t *testing.T) {
	var a Account
	a.Deposit(-50)
	a.Deposit(0)
	if got := a.Balance(); got != 0 {
		t.Errorf("Balance() after ignored deposits = %d, want 0", got)
	}
	if err := a.Withdraw(-10); err != nil {
		t.Errorf("Withdraw(-10) error = %v, want nil", err)
	}
}
