# 10 — Valid anagram

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/easy/10-lc242-valid-anagram) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/10-lc242-valid-anagram/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/10-lc242-valid-anagram/leetcode_test.go)

## Task

In `leetcode.go`, implement `IsAnagram(s, t string) bool`. Return `true` when `t` is made of the same bytes as `s`, with the same count of each, in any order. Two empty strings are anagrams.

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/easy/10-lc242-valid-anagram
```

The tests fail until you implement the function.

## Hints

- Different lengths can never be anagrams, so check that first.
- Count the bytes of `s` in an array of 256 counts, then subtract the counts of `t`.
- The strings are equal in length, so every count that is not zero means a mismatch.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Adding one for each byte of `s` and subtracting one for each byte of `t` leaves zero everywhere exactly when the counts match.
- The length check comes first, so the loop never reads past the end of `t`.
- Using a fixed array of 256 counts means no map, and it works for any bytes, not just letters.

```go
func IsAnagram(s, t string) bool {
	if len(s) != len(t) {
		return false
	}
	var counts [256]int
	for i := 0; i < len(s); i++ {
		counts[s[i]]++
		counts[t[i]]--
	}
	for _, c := range counts {
		if c != 0 {
			return false
		}
	}
	return true
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/easy/10-lc242-valid-anagram`.

</details>
