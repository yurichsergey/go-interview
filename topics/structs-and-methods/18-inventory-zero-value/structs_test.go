package exercise

import (
	"errors"
	"testing"
)

func TestZeroValueAddWorks(t *testing.T) {
	var inv Inventory
	inv.Add("apple", 3)
	if got := inv.Count("apple"); got != 3 {
		t.Errorf("Count(apple) = %d, want 3", got)
	}
}

func TestCountUnknownIsZero(t *testing.T) {
	var inv Inventory
	if got := inv.Count("pear"); got != 0 {
		t.Errorf("Count(pear) on empty inventory = %d, want 0", got)
	}
}

func TestRemove(t *testing.T) {
	var inv Inventory
	inv.Add("apple", 5)
	if err := inv.Remove("apple", 2); err != nil {
		t.Fatalf("Remove(apple, 2) error = %v, want nil", err)
	}
	if got := inv.Count("apple"); got != 3 {
		t.Errorf("Count(apple) = %d, want 3", got)
	}
}

func TestRemoveTooMany(t *testing.T) {
	var inv Inventory
	inv.Add("apple", 1)
	err := inv.Remove("apple", 2)
	if !errors.Is(err, ErrNotEnough) {
		t.Errorf("Remove(apple, 2) error = %v, want ErrNotEnough", err)
	}
	if got := inv.Count("apple"); got != 1 {
		t.Errorf("failed Remove changed Count to %d, want 1", got)
	}
	if err := inv.Remove("missing", 1); !errors.Is(err, ErrNotEnough) {
		t.Errorf("Remove(missing, 1) error = %v, want ErrNotEnough", err)
	}
}

func TestNonPositiveQuantitiesDoNothing(t *testing.T) {
	var inv Inventory
	inv.Add("apple", 0)
	inv.Add("apple", -4)
	if got := inv.Count("apple"); got != 0 {
		t.Errorf("Count(apple) after ignored Adds = %d, want 0", got)
	}
	inv.Add("apple", 2)
	if err := inv.Remove("apple", -1); err != nil {
		t.Errorf("Remove(apple, -1) error = %v, want nil", err)
	}
	if got := inv.Count("apple"); got != 2 {
		t.Errorf("Count(apple) = %d, want 2", got)
	}
}
