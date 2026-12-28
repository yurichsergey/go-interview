package exercise

import (
	"fmt"
	"testing"
)

func TestCentsString(t *testing.T) {
	tests := []struct {
		in   Cents
		want string
	}{
		{0, "$0.00"},
		{5, "$0.05"},
		{105, "$1.05"},
		{123456, "$1234.56"},
		{-250, "-$2.50"},
		{-7, "-$0.07"},
	}
	for _, tt := range tests {
		if got := tt.in.String(); got != tt.want {
			t.Errorf("Cents(%d).String() = %q, want %q", int64(tt.in), got, tt.want)
		}
	}
}

func TestFmtUsesString(t *testing.T) {
	if got := fmt.Sprint(Cents(105)); got != "$1.05" {
		t.Errorf("fmt.Sprint(Cents(105)) = %q, want $1.05", got)
	}
}
