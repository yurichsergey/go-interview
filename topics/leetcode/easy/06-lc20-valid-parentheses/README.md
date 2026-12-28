# 06 — Valid parentheses

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/leetcode/easy/06-lc20-valid-parentheses) · [leetcode.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/06-lc20-valid-parentheses/leetcode.go) · [leetcode_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/leetcode/easy/06-lc20-valid-parentheses/leetcode_test.go)

## Task

In `leetcode.go`, implement `IsValid(s string) bool`. The string holds only `(`, `)`, `[`, `]`, `{` and `}`. It is valid when every opening bracket is closed by a bracket of the same kind, in the correct order. The empty string is valid.

Do not change the signature.

## Run the tests

```bash
go test ./topics/leetcode/easy/06-lc20-valid-parentheses
```

The tests fail until you implement the function.

## Hints

- A stack holds the opening brackets that are still waiting for a closer.
- A closing bracket must match the top of the stack. If it does not, the string is invalid.
- At the end, the stack must be empty, or some bracket was never closed.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The most recent unclosed opening bracket must be the one that closes next, which is exactly what a stack gives.
- A map from closer to opener makes the check a single lookup, and it keeps the code short.
- A non-empty stack at the end means some opener was never closed, so the string is not valid.

```go
func IsValid(s string) bool {
	closer := map[byte]byte{')': '(', ']': '[', '}': '{'}
	var stack []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if open, ok := closer[c]; ok {
			if len(stack) == 0 || stack[len(stack)-1] != open {
				return false
			}
			stack = stack[:len(stack)-1]
			continue
		}
		stack = append(stack, c)
	}
	return len(stack) == 0
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/leetcode/easy/06-lc20-valid-parentheses`.

</details>
