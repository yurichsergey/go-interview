package exercise

import (
	"sync"
	"testing"
	"time"
)

func TestTransferMovesMoney(t *testing.T) {
	a := NewAccount(1, 100)
	b := NewAccount(2, 50)
	if !Transfer(a, b, 30) {
		t.Fatal("Transfer(30) with enough money = false, want true")
	}
	if got := a.Balance(); got != 70 {
		t.Errorf("from balance = %d, want 70", got)
	}
	if got := b.Balance(); got != 80 {
		t.Errorf("to balance = %d, want 80", got)
	}
}

func TestTransferInsufficientFunds(t *testing.T) {
	a := NewAccount(1, 10)
	b := NewAccount(2, 0)
	if Transfer(a, b, 11) {
		t.Error("Transfer(11) with 10 available = true, want false")
	}
	if a.Balance() != 10 || b.Balance() != 0 {
		t.Errorf("balances changed to %d and %d after a refused transfer", a.Balance(), b.Balance())
	}
}

func TestTransfersInBothDirectionsDoNotDeadlock(t *testing.T) {
	a := NewAccount(1, 1000)
	b := NewAccount(2, 1000)

	var wg sync.WaitGroup
	for range 100 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			Transfer(a, b, 1)
		}()
		go func() {
			defer wg.Done()
			Transfer(b, a, 1)
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("transfers did not finish within 5s: probably a deadlock")
	}

	if total := a.Balance() + b.Balance(); total != 2000 {
		t.Errorf("total money = %d, want 2000", total)
	}
	if a.Balance() != 1000 || b.Balance() != 1000 {
		t.Errorf("balances = %d and %d, want 1000 and 1000", a.Balance(), b.Balance())
	}
}
