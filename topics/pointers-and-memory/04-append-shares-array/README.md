# 04 — Two appends to one slice share the array

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/04-append-shares-array) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/04-append-shares-array/main.go)

## Question

```go
func main() {
	a := make([]int, 3, 10)
	b := append(a, 4)
	c := append(a, 5)

	fmt.Println(len(a), len(b), len(c))
	fmt.Println(b[3], c[3])
}
```

Predict the two lines. `a` has room for 10 elements. Does the second `append` write into the same array as the first? What is `b[3]` after both calls?

Run it: `go run ./topics/pointers-and-memory/04-append-shares-array`

<details markdown="1">
<summary>Answer</summary>

```text
3 4 4
5 5
```

**Explanation**

- `append` reuses the array when the capacity allows it. `a` has capacity 10 and length 3, so `b` and `c` both use the same array.
- `b := append(a, 4)` writes `4` at index 3, and `b` has length 4. `c := append(a, 5)` writes `5` at the same index 3 and has length 4.
- Both appends wrote to the same memory, so `b[3]` is now `5`, not `4`. `b` and `c` show the same data.
- To keep two results apart, copy the slice before appending, or use a full slice expression such as `a[:3:3]`, which forces the next `append` to allocate.

</details>
