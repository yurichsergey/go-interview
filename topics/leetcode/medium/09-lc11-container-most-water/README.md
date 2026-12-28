# 09 — Container with most water

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/medium/09-lc11-container-most-water) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/09-lc11-container-most-water/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/09-lc11-container-most-water/leetcode_test.go)

## Task

In `leetcode.go`, implement `MaxArea(height []int) int`. Line `i` stands at `x = i` with height `height[i]`. Choose two lines. The water they hold is the distance between them times the shorter height. Return the largest possible area.

Do not change the signature. The run time must be O(n).

## Run the tests

```bash
go test ./topics/leetcode/medium/09-lc11-container-most-water
```

The tests fail until you implement the function.

## Hints

- Start with the widest pair: one index at each end.
- Measure the area, then move the index of the shorter line inward.
- Moving the taller line inward can never give a bigger area, because the width shrinks and the height is still limited by the shorter line.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The width shrinks as the pointers move in, so only a taller line can make up for it. The shorter line is the one that limits the area, so it is the one to move.
- Each step discards one line that cannot be part of a better answer, so the scan is O(n).
- Trying every pair would be O(n²). The two-pointer argument is the key idea of the problem.

```go
func MaxArea(height []int) int {
	best := 0
	i, j := 0, len(height)-1
	for i < j {
		h := min(height[i], height[j])
		best = max(best, h*(j-i))
		if height[i] < height[j] {
			i++
		} else {
			j--
		}
	}
	return best
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/medium/09-lc11-container-most-water`.

</details>
