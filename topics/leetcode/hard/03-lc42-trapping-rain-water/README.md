# 03 — Trapping rain water

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/hard/03-lc42-trapping-rain-water) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/hard/03-lc42-trapping-rain-water/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/hard/03-lc42-trapping-rain-water/leetcode_test.go)

## Task

In `leetcode.go`, implement `Trap(height []int) int`. Each entry is a bar of width 1. Return how much water the bars hold after rain. Water sits in a dip only up to the lower of the tallest bars on its left and right.

- `[0 1 0 2 1 0 1 3 2 1 2 1]` holds `6` units.
- `[4 2 0 3 2 5]` holds `9` units.

Run in O(n) time with O(1) extra space.

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/hard/03-lc42-trapping-rain-water
```

The tests fail until you implement the function.

## Hints

- For each bar, the water above it is the lower of the highest bar to its left and the highest bar to its right, minus its own height.
- Precompute those highest bars in two arrays, then add up the water. That works, but it uses O(n) space.
- Two pointers can do it in one pass. Always work on the side whose bar is shorter, because that side's highest bar limits the water there.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- If the left bar at `i` is shorter than the right bar at `j`, the water over `i` is limited by the highest bar on the left, because there is a taller bar on the right, at least as tall as `height[j]`. So the left side can be settled without knowing the rest of the right side.
- The symmetric argument handles the other side. Each bar is settled once, so the scan is O(n).
- Only two running maxima are kept, so the extra space is O(1).

```go
func Trap(height []int) int {
	i, j := 0, len(height)-1
	leftMax, rightMax := 0, 0
	water := 0
	for i < j {
		if height[i] < height[j] {
			leftMax = max(leftMax, height[i])
			water += leftMax - height[i]
			i++
		} else {
			rightMax = max(rightMax, height[j])
			water += rightMax - height[j]
			j--
		}
	}
	return water
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/hard/03-lc42-trapping-rain-water`.

</details>
