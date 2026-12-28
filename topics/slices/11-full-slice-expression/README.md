# 11 — Full slice expression `s[low:high:max]`

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/11-full-slice-expression) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/11-full-slice-expression/main.go)

## Question

```go
s := []int{1, 2, 3, 4, 5}

a := s[1:3]
a = append(a, 99)
fmt.Println("s after appending to a:", s)

b := s[1:3:3]
b = append(b, 77)
fmt.Println("s after appending to b:", s)
fmt.Println("b:", b, "cap(b) =", cap(b))
```

Predict the three printed lines.

Run it: `go run ./topics/slices/11-full-slice-expression`

<details markdown="1">
<summary>Answer</summary>

```text
s after appending to a: [1 2 3 99 5]
s after appending to b: [1 2 3 99 5]
b: [2 3 77] cap(b) = 4
```

**Explanation**

- `s[1:3]` has `cap 4`, so `append(a, 99)` writes into `s[3]`. `s` changes.
- `s[1:3:3]` is a **full slice expression**. The third index sets `cap = max - low = 3 - 1 = 2`. Now `len == cap`, so `append` must allocate a new array.
- After that, `b` no longer shares memory with `s`. The second `append` does not change `s`, which stays `[1 2 3 99 5]`.
- The exact `cap(b) = 4` is the result of growing a full slice of length 2. It is not guaranteed by the language.
- Use `s[low:high:high]` whenever you return a sub-slice and want the caller's `append` to be safe.

</details>
