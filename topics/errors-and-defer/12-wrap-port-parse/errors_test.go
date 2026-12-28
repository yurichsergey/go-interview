package exercise

import (
	"errors"
	"strconv"
	"testing"
)

func TestParsePortValid(t *testing.T) {
	for _, s := range []string{"1", "8080", "65535"} {
		got, err := ParsePort(s)
		if err != nil {
			t.Errorf("ParsePort(%q) error = %v, want nil", s, err)
			continue
		}
		want, _ := strconv.Atoi(s)
		if got != want {
			t.Errorf("ParsePort(%q) = %d, want %d", s, got, want)
		}
	}
}

func TestParsePortSyntaxError(t *testing.T) {
	_, err := ParsePort("http")
	if !errors.Is(err, strconv.ErrSyntax) {
		t.Errorf("ParsePort(\"http\") error = %v, want it to wrap strconv.ErrSyntax", err)
	}
}

func TestParsePortRange(t *testing.T) {
	for _, s := range []string{"0", "-1", "65536", "70000"} {
		_, err := ParsePort(s)
		if !errors.Is(err, ErrPortRange) {
			t.Errorf("ParsePort(%q) error = %v, want it to wrap ErrPortRange", s, err)
		}
	}
}
