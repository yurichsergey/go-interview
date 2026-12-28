# 06 — Range gives you a copy

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/06-range-copies-values) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/06-range-copies-values/main.go)

## Question

```go
type Point struct{ X, Y int }

func main() {
	pts := []Point{ {1, 2}, {3, 4} }

	for _, p := range pts {
		p.X *= 10
	}
	fmt.Println(pts)

	for i := range pts {
		pts[i].X *= 10
	}
	fmt.Println(pts)
}
```

Predict the output of both `Println` calls. Which loop changes the slice?

Run it: `go run ./topics/structs-and-methods/06-range-copies-values`

<details markdown="1">
<summary>Answer</summary>

```text
[{1 2} {3 4}]
[{10 2} {30 4}]
```

**Explanation**

- `for _, p := range pts` assigns each element to `p`, which is a copy of the struct. Changing `p.X` changes the copy, so the slice is unchanged.
- `for i := range pts` gives you the index. `pts[i].X` is the element in the slice, so the change stays.
- The same trap applies to `range` over an array or a map of structs. Change the element through its index or through a pointer.

</details>
