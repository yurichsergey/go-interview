package exercise

import "testing"

// closedWith returns a closed channel that holds vals.
func closedWith(vals ...int) <-chan int {
	ch := make(chan int, len(vals))
	for _, v := range vals {
		ch <- v
	}
	close(ch)
	return ch
}

func TestSum(t *testing.T) {
	tests := []struct {
		name string
		in   <-chan int
		want int
	}{
		{"empty", closedWith(), 0},
		{"three", closedWith(1, 2, 3), 6},
		{"negatives", closedWith(-1, 5), 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Sum(tt.in); got != tt.want {
				t.Errorf("Sum() = %d, want %d", got, tt.want)
			}
		})
	}
}
