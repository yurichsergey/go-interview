# 01 — `len` and `cap`

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/01-len-and-cap) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/01-len-and-cap/main.go)

## Question

```go
s := make([]int, 3, 10)
fmt.Println(len(s), cap(s))

s = append(s, 1)
fmt.Println(len(s), cap(s), s)
```

What does the program print? Why does `cap` stay the same after `append`?

Run it: `go run ./topics/slices/01-len-and-cap`

<details markdown="1">
<summary>Answer</summary>

```text
3 10
4 10 [0 0 0 1]
```

**Explanation**

- `make([]int, 3, 10)` creates a slice with `len = 3` (visible elements) and `cap = 10` (room in the backing array).
- `append` writes into the free space of the existing array when `len < cap`. No new array is allocated, so `cap` stays `10`.
- A new array is allocated only when `len` would exceed `cap`.

</details>
