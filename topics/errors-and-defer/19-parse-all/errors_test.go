package exercise

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestParseAllAllValid(t *testing.T) {
	got, err := ParseAll([]string{"1", "2", "3"})
	if err != nil {
		t.Fatalf("ParseAll() error = %v, want nil", err)
	}
	if !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("ParseAll() = %v, want [1 2 3]", got)
	}
}

func TestParseAllSomeInvalid(t *testing.T) {
	got, err := ParseAll([]string{"1", "x", "3", "y"})
	if !slices.Equal(got, []int{1, 3}) {
		t.Errorf("ParseAll() values = %v, want [1 3]", got)
	}
	if !errors.Is(err, strconv.ErrSyntax) {
		t.Fatalf("ParseAll() error = %v, want it to wrap strconv.ErrSyntax", err)
	}
	for _, want := range []string{"item 1", "item 3"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err.Error(), want)
		}
	}
}

func TestParseAllEmpty(t *testing.T) {
	got, err := ParseAll(nil)
	if err != nil || len(got) != 0 {
		t.Errorf("ParseAll(nil) = %v, %v; want no values and nil error", got, err)
	}
}
