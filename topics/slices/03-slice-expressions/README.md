# 03 — Slice expressions and their `len` / `cap`

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/03-slice-expressions) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/03-slice-expressions/main.go)

## Question

```go
s := []int{0, 1, 2, 3, 4, 5, 6, 7}

a := s[2:5]
fmt.Println(a, len(a), cap(a))

b := s[:3]
fmt.Println(b, len(b), cap(b))

c := s[4:]
fmt.Println(c, len(c), cap(c))

d := a[1:4]
fmt.Println(d, len(d), cap(d))
```

Predict every line, paying special attention to `d`.

Run it: `go run ./topics/slices/03-slice-expressions`

<details markdown="1">
<summary>Answer</summary>

```text
[2 3 4] 3 6
[0 1 2] 3 8
[4 5 6 7] 4 4
[3 4 5] 3 5
```

**Explanation**

- For `s[low:high]`, the new `len` is `high - low`.
- The new `cap` is `cap(s) - low`: capacity runs from `low` to the end of the original backing array.
- `a := s[2:5]` has `cap = 8 - 2 = 6`.
- `d := a[1:4]` is the surprise. `high = 4` is larger than `len(a) = 3`, but it is still within `cap(a) = 6`, so it is allowed. Slicing can reach past `len` up to `cap`. `d` starts at `s[3]`, so `cap(d) = 8 - 3 = 5`.

</details>
