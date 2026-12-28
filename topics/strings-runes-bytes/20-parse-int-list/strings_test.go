package exercise

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestParseIntsValid(t *testing.T) {
	tests := []struct {
		in   string
		want []int
	}{
		{"4", []int{4}},
		{"1, 2,3", []int{1, 2, 3}},
		{" -5 ,  10 ", []int{-5, 10}},
	}
	for _, tt := range tests {
		got, err := ParseInts(tt.in)
		if err != nil || !slices.Equal(got, tt.want) {
			t.Errorf("ParseInts(%q) = %v, %v; want %v, nil", tt.in, got, err, tt.want)
		}
	}
}

func TestParseIntsEmpty(t *testing.T) {
	got, err := ParseInts("")
	if err != nil || len(got) != 0 {
		t.Errorf("ParseInts(\"\") = %v, %v; want no values and nil error", got, err)
	}
}

func TestParseIntsInvalid(t *testing.T) {
	got, err := ParseInts("1,x")
	if got != nil {
		t.Errorf("ParseInts(\"1,x\") values = %v, want nil", got)
	}
	if !errors.Is(err, strconv.ErrSyntax) {
		t.Fatalf("ParseInts(\"1,x\") error = %v, want it to wrap strconv.ErrSyntax", err)
	}
	if !strings.Contains(err.Error(), "item 1") {
		t.Errorf("error %q does not name item 1", err.Error())
	}
}
