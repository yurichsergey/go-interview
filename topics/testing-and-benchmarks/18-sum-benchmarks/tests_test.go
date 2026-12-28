package exercise

import (
	"fmt"
	"testing"
)

func TestSum(t *testing.T) {
	if got := Sum([]int{1, 2, 3, 4}); got != 10 {
		t.Errorf("Sum(1 2 3 4) = %d, want 10", got)
	}
	if got := Sum(nil); got != 0 {
		t.Errorf("Sum(nil) = %d, want 0", got)
	}
}

// Sub-benchmarks give each input size its own result line, for example
// BenchmarkSum/n=1000. Compare sizes to see how the cost grows.
func BenchmarkSum(b *testing.B) {
	for _, n := range []int{10, 1000} {
		xs := make([]int, n)
		for i := range xs {
			xs[i] = i
		}
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			for range b.N {
				Sum(xs)
			}
		})
	}
}
