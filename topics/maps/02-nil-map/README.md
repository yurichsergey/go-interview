# 02 — The nil map

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/02-nil-map) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/02-nil-map/main.go)

## Question

```go
var m map[string]int
fmt.Println(m == nil, len(m), m["x"])

delete(m, "x")
fmt.Println("delete on a nil map is a no-op")

defer func() {
	fmt.Println("recovered:", recover())
}()
m["x"] = 1
fmt.Println("not reached")
```

Predict every line the program prints. Which operations are safe on a nil map, and which one panics?

Run it: `go run ./topics/maps/02-nil-map`

<details markdown="1">
<summary>Answer</summary>

```text
true 0 0
delete on a nil map is a no-op
recovered: assignment to entry in nil map
```

**Explanation**

- A `var m map[K]V` is `nil`. You can read it, take its `len`, range over it and call `delete` on it. All of these are safe.
- Writing to a nil map panics: `assignment to entry in nil map`. `m["x"] = 1` is the line that panics, so `not reached` is never printed.
- The `defer` with `recover` catches the panic only so the program can finish. Without it, the program exits with the panic.
- Fix: create the map before writing, with `m := make(map[string]int)` or `m := map[string]int{}`.

</details>
