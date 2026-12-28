# 13 — Coin change

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/medium/13-lc322-coin-change) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/13-lc322-coin-change/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/13-lc322-coin-change/leetcode_test.go)

## Task

In `leetcode.go`, implement `CoinChange(coins []int, amount int) int`. You have an unlimited number of each coin. Return the fewest coins that add up to `amount`, or `-1` when no combination works. An amount of `0` needs `0` coins.

- `CoinChange([1, 2, 5], 11)` is `3`, because `5 + 5 + 1`.
- `CoinChange([2], 3)` is `-1`.
- The coin values are positive.

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/medium/13-lc322-coin-change
```

The tests fail until you implement the function.

## Hints

- Build a table `fewest[a]` for every amount `a` from `0` up to `amount`.
- `fewest[a]` is `1` more than the best of `fewest[a-c]` over every coin `c` that is no bigger than `a`, skipping amounts that cannot be made.
- The greedy choice (always take the biggest coin) is wrong for coins such as `1, 3, 4`. The table is what makes it correct.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The table is built from small amounts to large ones. Each entry depends only on smaller amounts, so they are already known when needed.
- Trying every coin at each amount means the answer for `amount` covers every way to make the last coin, which greedy does not do.
- The time is O(amount × number of coins), which is fine for the sizes in this problem.

```go
func CoinChange(coins []int, amount int) int {
	const unreachable = -1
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
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/medium/13-lc322-coin-change`.

</details>
