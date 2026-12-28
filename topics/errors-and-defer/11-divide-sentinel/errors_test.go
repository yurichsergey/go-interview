package exercise

import (
	"errors"
	"testing"
)

func TestDivide(t *testing.T) {
	tests := []struct {
		a, b int
		want int
	}{
		{10, 2, 5},
		{-9, 3, -3},
		{0, 7, 0},
	}
	for _, tt := range tests {
		got, err := Divide(tt.a, tt.b)
		if err != nil || got != tt.want {
			t.Errorf("Divide(%d, %d) = %d, %v; want %d, nil", tt.a, tt.b, got, err, tt.want)
		}
	}
}

func TestDivideByZero(t *testing.T) {
	got, err := Divide(5, 0)
	if !errors.Is(err, ErrDivideByZero) {
		t.Errorf("Divide(5, 0) error = %v, want ErrDivideByZero", err)
	}
	if got != 0 {
		t.Errorf("Divide(5, 0) = %d, want 0", got)
	}
}
