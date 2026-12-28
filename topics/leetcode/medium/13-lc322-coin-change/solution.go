//go:build solution

package exercise

// CoinChange returns the fewest coins that add up to amount. You have an unlimited number
// of each coin in coins. It returns -1 when the amount cannot be made. An amount of 0
// needs 0 coins.
func CoinChange(coins []int, amount int) int {
	const unreachable = -1
	// fewest[a] is the fewest coins for amount a, or 0 when a is not reachable yet.
	fewest := make([]int, amount+1)
	for a := 1; a <= amount; a++ {
		best := -1
		for _, c := range coins {
			if c > a || fewest[a-c] == unreachable {
				continue
			}
			if best == -1 || fewest[a-c]+1 < best {
				best = fewest[a-c] + 1
			}
		}
		if best == -1 {
			fewest[a] = unreachable
		} else {
			fewest[a] = best
		}
	}
	return fewest[amount]
}
