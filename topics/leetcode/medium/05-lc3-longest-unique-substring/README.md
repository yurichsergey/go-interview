# 05 — Longest substring without repeats

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/medium/05-lc3-longest-unique-substring) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/05-lc3-longest-unique-substring/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/medium/05-lc3-longest-unique-substring/leetcode_test.go)

## Task

In `leetcode.go`, implement:

- `LongestUniqueSubstring(s string) int` — the length, in runes, of the longest substring of `s` with no repeated rune. For `""`, return `0`.

Examples: `"abcabcbb"` gives `3` (`"abc"`), `"bbbbb"` gives `1`, `"pwwkew"` gives `3` (`"wke"`).

Do not change the function signature.

## Run the tests

```bash
go test ./topics/leetcode/medium/05-lc3-longest-unique-substring
```

The tests fail until you implement the function.

## Hints

- Use a sliding window with a left edge `start` and a right edge that moves one rune at a time.
- Keep a map from each rune to the index where it last appeared.
- When a rune repeats inside the window, move `start` just past its previous index. Check that the previous index is inside the window (at or after `start`), because an old entry outside the window must be ignored.
- Work with `[]rune(s)` so that multi-byte characters count as one each.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The window `[start, i]` always has no repeats. Each step either extends it by one rune or moves `start` forward.
- `last[r]` is the index of the most recent `r`. If it is at or after `start`, the window contains a repeat, so `start` moves to one past it.
- The check `j >= start` matters. In `"abba"`, the second `a` was last seen at index 0, which is before the window's start at 2. Moving `start` backwards would make the window wrong.
- Each rune is visited once, so the time is O(n). The map holds at most one entry per distinct rune.

```go
func LongestUniqueSubstring(s string) int {
	last := make(map[rune]int)
	best, start := 0, 0
	for i, r := range []rune(s) {
		if j, ok := last[r]; ok && j >= start {
			start = j + 1
		}
		last[r] = i
		if n := i - start + 1; n > best {
			best = n
		}
	}
	return best
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/medium/05-lc3-longest-unique-substring`.

</details>
