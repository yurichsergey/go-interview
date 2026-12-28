# 03 — Shape area

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/03-shape-area) · [interfaces.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/03-shape-area/interfaces.go) · [interfaces_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/03-shape-area/interfaces_test.go)

## Task

A `Shape` is any type with an `Area() float64` method. The types `Rectangle` and `Circle` already exist. In `interfaces.go`, implement:

- `Rectangle.Area()` — width times height.
- `Circle.Area()` — `math.Pi * R * R`.
- `TotalArea(shapes []Shape) float64` — the sum of the areas. For no shapes, return `0`.

`TotalArea` must work for any type that satisfies `Shape`, not only the two above. Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/interfaces/03-shape-area
```

The tests fail until you implement the functions.

## Hints

- Inside `TotalArea`, call `s.Area()` on each element. You do not need a type switch.
- `math.Pi` is the constant for pi.
- Compare floats with a small tolerance, as the test does, because `math.Pi` is not exact.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Any type with an `Area` method satisfies `Shape`, so `TotalArea` does not need to know which shapes it gets. This is the main benefit of interfaces: code depends on behaviour, not on concrete types.
- Both `Area` methods use value receivers, so `Rectangle{}` and `Circle{}` (not pointers) satisfy `Shape`.

```go
func (r Rectangle) Area() float64 {
	return r.W * r.H
}

func (c Circle) Area() float64 {
	return math.Pi * c.R * c.R
}

func TotalArea(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/interfaces/03-shape-area`.

</details>
