# 02 — nil slice vs empty slice

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/02-nil-vs-empty) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/02-nil-vs-empty/main.go)

## Question

```go
var a []int
b := []int{}
c := make([]int, 0)

fmt.Println(a == nil, b == nil, c == nil)
fmt.Println(len(a), len(b), len(c))
fmt.Println(a, b, c)

a = append(a, 1)
fmt.Println(a)
```

What is printed on each of the four lines?

Run it: `go run ./topics/slices/02-nil-vs-empty`

<details markdown="1">
<summary>Answer</summary>

```text
true false false
0 0 0
[] [] []
[1]
```

**Explanation**

- `var a []int` is a **nil** slice: it has no backing array and compares equal to `nil`.
- `[]int{}` and `make([]int, 0)` are **empty but non-nil**: they point to a valid (zero-size) array.
- All three have `len == 0`, and `fmt` prints them the same way (`[]`).
- `append` works on a nil slice, so you never need to check for nil before appending.

In JSON encoding this difference is visible: a nil slice becomes `null`, an empty one becomes `[]`.

</details>
