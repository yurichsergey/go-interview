package exercise

import "testing"

func TestReduceSum(t *testing.T) {
	sum := Reduce([]int{1, 2, 3, 4}, 0, func(acc, x int) int { return acc + x })
	if sum != 10 {
		t.Errorf("Reduce(sum) = %d, want 10", sum)
	}
}

func TestReduceConcatChangesType(t *testing.T) {
	// The accumulator is a string, and the elements are ints.
	s := Reduce([]int{1, 2, 3}, "", func(acc string, x int) string {
		if acc == "" {
			return string(rune('0' + x))
		}
		return acc + "," + string(rune('0'+x))
	})
	if s != "1,2,3" {
		t.Errorf("Reduce(join) = %q, want \"1,2,3\"", s)
	}
}

func TestReduceEmpty(t *testing.T) {
	got := Reduce([]string{}, 42, func(acc int, s string) int { return acc + len(s) })
	if got != 42 {
		t.Errorf("Reduce(empty) = %d, want the init value 42", got)
	}
}
