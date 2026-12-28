//go:build solution

package exercise

// MinDistance returns the fewest single-byte operations needed to turn word1 into word2.
// The allowed operations are inserting a byte, deleting a byte, and replacing a byte.
// Use dynamic programming.
func MinDistance(word1, word2 string) int {
	m, n := len(word1), len(word2)
	// dp[j] is the distance between word1[:i] and word2[:j] for the current row i. The
	// row is reused, so the extra space is O(n).
	dp := make([]int, n+1)
	for j := range dp {
		dp[j] = j
	}
	for i := 1; i <= m; i++ {
		diag := dp[0] // dp[i-1][j-1]
		dp[0] = i
		for j := 1; j <= n; j++ {
			above := dp[j] // dp[i-1][j]
			if word1[i-1] == word2[j-1] {
				dp[j] = diag
			} else {
				dp[j] = 1 + min(diag, above, dp[j-1])
			}
			diag = above
		}
	}
	return dp[n]
}
