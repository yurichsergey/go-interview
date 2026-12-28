# 02 — new, make and the zero value

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/02-new-vs-make) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/02-new-vs-make/main.go)

## Question

```go
func main() {
	p := new(int)
	fmt.Printf("%T %v\n", p, *p)

	s := make([]int, 2, 5)
	fmt.Printf("%T %v %d %d\n", s, s, len(s), cap(s))

	m := make(map[string]int)
	fmt.Println(m == nil, len(m))

	var nilMap map[string]int
	fmt.Println(nilMap == nil)
}
```

Predict the four lines. `new(T)` returns a `*T`. Which of these values are `nil`, and what are the length and capacity of `s`?

Run it: `go run ./topics/pointers-and-memory/02-new-vs-make`

<details markdown="1">
<summary>Answer</summary>

```text
*int 0
[]int [0 0] 2 5
false 0
true
```

**Explanation**

- `new(int)` allocates a zeroed `int` and returns its address, so `*p` is `0`.
- `make` creates slices, maps and channels, and it takes a length and an optional capacity. `make([]int, 2, 5)` has length `2` and capacity `5`.
- `make(map...)` returns a usable empty map, so it is not `nil`. A `var` map declaration is `nil`, and writing to it panics.
- Use `new` for a value you need a pointer to, and `make` for the three built-in reference types.

</details>
