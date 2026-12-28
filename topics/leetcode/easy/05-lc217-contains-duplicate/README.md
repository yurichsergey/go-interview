# 05 — Contains duplicate

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/easy/05-lc217-contains-duplicate) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/05-lc217-contains-duplicate/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/05-lc217-contains-duplicate/leetcode_test.go)

## Task

In `leetcode.go`, implement `ContainsDuplicate(nums []int) bool`. Return `true` when some value appears at least twice, and `false` when every value is different. An empty slice has no duplicates.

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/easy/05-lc217-contains-duplicate
```

The tests fail until you implement the function.

## Hints

- A set remembers the values seen so far. The first value already in the set is a duplicate.
- A `map[int]struct{}` is a set in Go.
- You can also sort a copy and compare neighbours, but that is O(n log n).

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The set answers "have I seen this value?" in one step on average, so the whole scan is O(n).
- The function returns as soon as it finds a repeat, so it can stop early.
- `struct{}` is zero-size, so the set stores only the keys.

```go
func ContainsDuplicate(nums []int) bool {
	seen := make(map[int]struct{}, len(nums))
	for _, n := range nums {
		if _, ok := seen[n]; ok {
			return true
		}
		seen[n] = struct{}{}
	}
	return false
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/easy/05-lc217-contains-duplicate`.

</details>
