# 05 — When append copies to a new array

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/05-append-reallocates) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/05-append-reallocates/main.go)

## Question

```go
func main() {
	a := []int{1, 2, 3}
	b := append(a, 4)
	b[0] = 9
	fmt.Println(a, b)

	c := make([]int, 2, 4)
	d := append(c, 7)
	d[0] = 8
	fmt.Println(c, d)
}
```

Predict the two lines. In the first case, `a` is full, so `append` cannot reuse its array. In the second case, there is room. Which slices change, and which do not?

Run it: `go run ./topics/pointers-and-memory/05-append-reallocates`

<details markdown="1">
<summary>Answer</summary>

```text
[1 2 3] [9 2 3 4]
[8 0] [8 0 7]
```

**Explanation**

- The literal `[]int{1, 2, 3}` has capacity 3. Appending a fourth element needs a new array, so `b` is a copy. Changing `b[0]` leaves `a` alone.
- `c` has length 2 and capacity 4, so `append` writes `7` into the existing array. `d` and `c` share that array.
- `d[0] = 8` changes the shared array, so `c[0]` is also `8`.
- Whether `append` shares or copies depends on the capacity. Code that relies on one or the other is fragile, so do not mix up the two.

</details>
