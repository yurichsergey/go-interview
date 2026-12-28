# 03 — comparable and map keys

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/03-comparable-count) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/03-comparable-count/main.go)

## Question

```go
func CountUnique[T comparable](xs []T) int {
	seen := make(map[T]struct{})
	for _, x := range xs {
		seen[x] = struct{}{}
	}
	return len(seen)
}

func main() {
	fmt.Println(CountUnique([]string{"a", "b", "a"}))
	fmt.Println(CountUnique([]float64{1, 1.0, 2}))

	type pt struct{ X, Y int }
	fmt.Println(CountUnique([]pt{ {1, 2}, {1, 2}, {2, 1} }))

	nan := math.NaN()
	fmt.Println(CountUnique([]float64{nan, nan}))
}
```

Predict the four lines. The `comparable` constraint lets `T` be a map key. Which of these values are equal as keys? Is `NaN` equal to itself?

Run it: `go run ./topics/generics/03-comparable-count`

<details markdown="1">
<summary>Answer</summary>

```text
2
2
2
2
```

**Explanation**

- `comparable` allows `==` and `!=`, which a map key needs. `string`, numbers, and structs with comparable fields all satisfy it.
- `[]string{"a", "b", "a"}` has two distinct values.
- `1` and `1.0` are the same float, so `[]float64{1, 1.0, 2}` has two distinct values.
- The two `pt` values are equal, so the struct version has two.
- `NaN` is not equal to itself, so each `NaN` gets its own map entry. The two `NaN`s make two keys, even though they look the same.

</details>
