# 17 — Which types can be map keys?

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/17-struct-and-array-keys) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/17-struct-and-array-keys/main.go)

## Question

```go
type Point struct {
	X, Y int
}

visited := map[Point]bool{}
visited[Point{1, 2}] = true
fmt.Println(visited[Point{1, 2}], visited[Point{2, 1}])

grid := map[[2]int]string{}
grid[[2]int{0, 0}] = "origin"
fmt.Println(grid[[2]int{0, 0}], len(grid))
```

Predict both lines. Why does `map[[]int]string` not compile?

Run it: `go run ./topics/maps/17-struct-and-array-keys`

<details markdown="1">
<summary>Answer</summary>

```text
true false
origin 1
```

**Explanation**

- A map key must be comparable with `==`. Structs and arrays are comparable when all their fields or elements are, so `Point` and `[2]int` work as keys.
- Keys are compared field by field. `Point{1, 2}` and `Point{1, 2}` are the same key, and `Point{2, 1}` is a different one.
- `map[[]int]string` does not compile: `invalid map key type []int`. Slices, maps and functions are not comparable, so they cannot be keys. A struct that contains a slice is not a valid key either.
- To use a slice as a key, convert it to something comparable first, such as a string built with `fmt.Sprint` or an array of fixed size.

</details>
