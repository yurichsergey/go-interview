//go:build solution

package exercise

// MaxProfit returns the largest profit from one buy followed by one sell, where prices[i]
// is the price on day i. If no sale makes a profit, it returns 0.
func MaxProfit(prices []int) int {
	best := 0
	lowest := 0
	for i, p := range prices {
		if i == 0 || p < lowest {
			lowest = p
		}
		best = max(best, p-lowest)
	}
	return best
}
