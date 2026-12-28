package exercise

import (
	"slices"
	"testing"
)

func work(log *[]string) {
	defer Enter(log, "work")()
	*log = append(*log, "working")
}

func TestEnterExit(t *testing.T) {
	var log []string
	work(&log)
	want := []string{"enter work", "working", "exit work"}
	if !slices.Equal(log, want) {
		t.Errorf("log = %v, want %v", log, want)
	}
}

func TestNestedEnterExit(t *testing.T) {
	var log []string
	outer := func() {
		defer Enter(&log, "outer")()
		inner := func() {
			defer Enter(&log, "inner")()
		}
		inner()
	}
	outer()
	want := []string{"enter outer", "enter inner", "exit inner", "exit outer"}
	if !slices.Equal(log, want) {
		t.Errorf("log = %v, want %v", log, want)
	}
}
