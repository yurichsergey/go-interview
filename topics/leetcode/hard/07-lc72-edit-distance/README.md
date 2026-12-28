# 07 — Edit distance

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/hard/07-lc72-edit-distance) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/hard/07-lc72-edit-distance/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/hard/07-lc72-edit-distance/leetcode_test.go)

## Task

In `leetcode.go`, implement `MinDistance(word1, word2 string) int`. Return the fewest operations to turn `word1` into `word2`. Each operation changes one byte: insert, delete or replace.

- `"horse"` to `"ros"` takes `3` operations.
- `"intention"` to `"execution"` takes `5`.
- An empty word needs one insert per byte of the other word.

Use dynamic programming. Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/hard/07-lc72-edit-distance
```

The tests fail until you implement the function.

## Hints

- Let `d[i][j]` be the distance between the first `i` bytes of `word1` and the first `j` bytes of `word2`.
- If the last bytes match, `d[i][j] = d[i-1][j-1]`. Otherwise it is one more than the best of replace, delete and insert.
- Each row depends only on the row above it, so one row can be reused.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The three choices match the three operations. Replacing comes from the diagonal, deleting from the cell above, and inserting from the cell to the left.
- When the last bytes already match, no operation is needed, so the answer is the diagonal value.
- The solution keeps one row. `diag` holds the value of the cell above and to the left, which the update needs before the row is overwritten.

```go
func MinDistance(word1, word2 string) int {
	m, n := len(word1), len(word2)
	dp := make([]int, n+1)
	for j := range dp {
		dp[j] = j
	}
	for i := 1; i <= m; i++ {
		diag := dp[0]
		dp[0] = i
		for j := 1; j <= n; j++ {
			above := dp[j]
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
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/hard/07-lc72-edit-distance`.

</details>
