# 03 — Move zeroes to the end

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/easy/03-lc283-move-zeroes) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/03-lc283-move-zeroes/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/03-lc283-move-zeroes/leetcode_test.go)

## Task

In `leetcode.go`, implement `MoveZeroes(nums []int)`.

- Move all `0` values to the end of `nums`, **in place**.
- Keep the relative order of the non-zero values.
- Use O(1) extra memory and do one pass over the data, as far as possible.

Example: `[0 1 0 3 12]` becomes `[1 3 12 0 0]`.

## Run the tests

```bash
go test ./topics/leetcode/easy/03-lc283-move-zeroes
```

## Hints

- Reuse the write-pointer idea from slices exercise 16: copy every non-zero value forward to position `n`.
- After the copy, every position from `n` onward must hold `0`. Do you need a second pass for that?
- Think about why a single write per element is enough.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Pass 1 is slices exercise 16's filter with `keep = (v != 0)`. Non-zero values are written to `nums[0..n)` in their original order.
- Pass 2 fills `nums[n..]` with zeros. The values there are leftovers from the copy, so they must be overwritten.
- Each element is read once and written at most once in each pass, so the time is O(n) and the extra memory is O(1).
- The write position never gets ahead of the read position, so no value is overwritten before it is read.

```go
func MoveZeroes(nums []int) {
	n := 0
	for _, v := range nums {
		if v != 0 {
			nums[n] = v
			n++
		}
	}
	for i := n; i < len(nums); i++ {
		nums[i] = 0
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/easy/03-lc283-move-zeroes`.

</details>
