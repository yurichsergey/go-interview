# 09 — Sub-slices share the backing array

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/09-shared-backing-array) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/09-shared-backing-array/main.go)

## Question

```go
original := []int{1, 2, 3, 4, 5}
part := original[1:3]

part[0] = 99
fmt.Println("original:", original)
fmt.Println("part:    ", part)

original[2] = 42
fmt.Println("part after changing original:", part)
```

Predict the three printed lines.

Run it: `go run ./topics/slices/09-shared-backing-array`

<details markdown="1">
<summary>Answer</summary>

```text
original: [1 99 3 4 5]
part:     [99 3]
part after changing original: [99 42]
```

**Explanation**

- A slice is a small header (pointer, `len`, `cap`) that points into an array.
- `original[1:3]` creates a new header that points at `original[1]`. It does **not** copy the elements.
- Both headers point at the same memory, so a write through one is visible through the other.
- This is why `part` shows `42` after `original[2]` changed.

</details>
