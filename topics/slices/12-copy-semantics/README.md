# 12 — `copy` semantics

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/12-copy-semantics) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/12-copy-semantics/main.go)

## Question

```go
src := []int{1, 2, 3, 4, 5}
dst := make([]int, 3)

n := copy(dst, src)
fmt.Println(n, dst)

s := []int{1, 2, 3, 4, 5}
m := copy(s[1:], s)
fmt.Println(m, s)

t := []int{1, 2, 3, 4, 5}
copy(t, t[2:])
fmt.Println(t)
```

Predict the three printed lines. What does `copy` return, and what happens when source and destination overlap?

Run it: `go run ./topics/slices/12-copy-semantics`

<details markdown="1">
<summary>Answer</summary>

```text
3 [1 2 3]
4 [1 1 2 3 4]
[3 4 5 4 5]
```

**Explanation**

- `copy(dst, src)` copies `min(len(dst), len(src))` elements and returns that count.
- `copy` is safe with overlapping memory (it behaves like `memmove`). In `copy(s[1:], s)` the source is read as it was before the copy, so the result is a clean one-step shift to the right: `[1 1 2 3 4]`.
- `copy(t, t[2:])` shifts the tail to the front: `t[0..2] = [3 4 5]`, and the remaining elements keep their old values.
- `copy` does not grow the destination. It copies only into the existing `len`.

</details>
