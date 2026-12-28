//go:build solution

package exercise

import "math"

// FindMedianSortedArrays returns the median of the two sorted slices, as if they were
// merged into one sorted slice. For an even total, it is the mean of the two middle
// values. Use a binary search over the shorter slice, so the run time is O(log(min(m, n))).
// At least one of the slices is not empty.
func FindMedianSortedArrays(nums1, nums2 []int) float64 {
	a, b := nums1, nums2
	if len(a) > len(b) {
		a, b = b, a
	}
	m, n := len(a), len(b)
	half := (m + n + 1) / 2

	lo, hi := 0, m
	for lo <= hi {
		i := (lo + hi) / 2 // values taken from a
		j := half - i      // values taken from b

		aLeft, aRight := math.Inf(-1), math.Inf(1)
		bLeft, bRight := math.Inf(-1), math.Inf(1)
		if i > 0 {
			aLeft = float64(a[i-1])
		}
		if i < m {
			aRight = float64(a[i])
		}
		if j > 0 {
			bLeft = float64(b[j-1])
		}
		if j < n {
			bRight = float64(b[j])
		}

		switch {
		case aLeft > bRight:
			hi = i - 1
		case bLeft > aRight:
			lo = i + 1
		default:
			leftMax := math.Max(aLeft, bLeft)
			if (m+n)%2 == 1 {
				return leftMax
			}
			return (leftMax + math.Min(aRight, bRight)) / 2
		}
	}
	return 0
}
