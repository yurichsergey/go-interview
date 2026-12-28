# 04 — Minimum window substring

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/hard/04-lc76-minimum-window) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/hard/04-lc76-minimum-window/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/hard/04-lc76-minimum-window/leetcode_test.go)

## Task

In `leetcode.go`, implement `MinWindow(s, t string) string`. Return the shortest substring of `s` that contains every byte of `t`, counting repeats.

- `MinWindow("ADOBECODEBANC", "ABC")` is `"BANC"`.
- `MinWindow("a", "aa")` is `""`, because there is not enough `a`.
- If several windows have the shortest length, return the first.
- Use the ASCII bytes of the inputs.

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/hard/04-lc76-minimum-window
```

The tests fail until you implement the function.

## Hints

- Count how many of each byte `t` needs. Track how many bytes are still missing from the window.
- Grow the window to the right until nothing is missing. Then shrink it from the left while it still covers `t`, and record the shortest one.
- A count that goes below zero is fine. It means the window has extra copies of that byte.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The sliding window moves each pointer forward only, so the whole search is O(|s| + |t|).
- `missing` counts how many needed bytes are not yet in the window. A byte is "covered" when its need count goes from positive to zero, which is when `missing` drops.
- While the window covers `t`, it is shrunk from the left, and each covering size is checked for the best answer. Shrinking stops at the first size that stops covering `t`.

```go
func MinWindow(s, t string) string {
	var need [256]int
	for i := 0; i < len(t); i++ {
		need[t[i]]++
	}
	missing := len(t)

	bestStart, bestLen := 0, -1
	left := 0
	for right := 0; right < len(s); right++ {
		if need[s[right]] > 0 {
			missing--
		}
		need[s[right]]--

		for missing == 0 {
			if bestLen == -1 || right-left+1 < bestLen {
				bestStart, bestLen = left, right-left+1
			}
			need[s[left]]++
			if need[s[left]] > 0 {
				missing++
			}
			left++
		}
	}
	if bestLen == -1 {
		return ""
	}
	return s[bestStart : bestStart+bestLen]
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/hard/04-lc76-minimum-window`.

</details>
