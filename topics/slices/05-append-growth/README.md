# 05 — When does `append` reallocate?

**Difficulty:** Easy · **Type:** Predict the output (pattern)

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/05-append-growth) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/05-append-growth/main.go)

## Question

The program below appends 2000 integers one at a time and prints a line every time `cap` changes.

```go
var s []int
prev := -1
for i := 0; i < 2000; i++ {
	s = append(s, i)
	if cap(s) != prev {
		fmt.Printf("len=%d cap=%d\n", len(s), cap(s))
		prev = cap(s)
	}
}
```

Which `len` values trigger a reallocation? Why are the capacities not always exact powers of two?

Run it: `go run ./topics/slices/05-append-growth`

<details markdown="1">
<summary>Answer</summary>

Output from Go 1.26.1 (exact numbers can differ between Go versions):

```text
len=1 cap=4
len=5 cap=8
len=9 cap=16
len=17 cap=32
len=33 cap=64
len=65 cap=128
len=129 cap=256
len=257 cap=512
len=513 cap=848
len=849 cap=1280
len=1281 cap=1792
len=1793 cap=2560
```

**Explanation**

- A reallocation happens when `len` would exceed `cap`. The new array is a copy of the old one, so the old pointer stops pointing at the new elements.
- For small slices the capacity roughly doubles. For large slices the growth factor shrinks (towards about 1.25x), to avoid wasting memory.
- The result is then rounded up to the allocator's **size classes**, which is why values like `848` or `1280` appear.
- Do not rely on exact capacities in code. If you know the final size, pre-allocate with `make([]int, 0, n)`.

</details>
