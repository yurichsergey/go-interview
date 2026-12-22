package exercise

import (
	"bytes"
	"testing"
)

func TestHeader(t *testing.T) {
	data := []byte("hello, world")

	got := Header(data, 5)
	if !bytes.Equal(got, []byte("hello")) {
		t.Errorf("Header(data, 5) = %q, want %q", got, "hello")
	}

	if len(Header(data, 0)) != 0 {
		t.Error("Header(data, 0) must return an empty slice")
	}
}

func TestHeaderDoesNotShareMemory(t *testing.T) {
	data := []byte("abcdef")

	got := Header(data, 3)
	got[0] = 'X'

	if data[0] != 'a' {
		t.Errorf("modifying the result changed the input: data = %q", data)
	}
}

func TestHeaderExactCapacity(t *testing.T) {
	data := make([]byte, 1000)

	got := Header(data, 5)
	if cap(got) != len(got) {
		t.Errorf("cap = %d, want %d (the result must not keep a large array alive)", cap(got), len(got))
	}
}
