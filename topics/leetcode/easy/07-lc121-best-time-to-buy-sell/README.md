# 07 — Best time to buy and sell stock

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/easy/07-lc121-best-time-to-buy-sell) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/07-lc121-best-time-to-buy-sell/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/07-lc121-best-time-to-buy-sell/leetcode_test.go)

## Task

In `leetcode.go`, implement `MaxProfit(prices []int) int`. `prices[i]` is the price on day `i`. You buy on one day and sell on a later day. Return the largest profit you can make, or `0` if no sale makes a profit.

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/easy/07-lc121-best-time-to-buy-sell
```

The tests fail until you implement the function.

## Hints

- Walk the prices once, and keep the lowest price seen so far.
- At each day, the best sale is today's price minus that lowest price.
- Keep the largest of those differences.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The lowest price so far is the best day to have bought, so each sale is compared against it.
- The profit can never be negative in the answer, because the start value of the best is `0`.
- One pass gives O(n) time and O(1) extra space. Trying every pair of days would be O(n²).

```go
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
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/easy/07-lc121-best-time-to-buy-sell`.

</details>
