# 01 — The zero value of a struct

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/01-zero-value-struct) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/01-zero-value-struct/main.go)

## Question

```go
type Point struct {
	X, Y  int
	Label string
	Tags  []string
}

func main() {
	var p Point
	fmt.Println(p)
	fmt.Printf("%+v\n", p)
	fmt.Println(p.Tags == nil, p.Label == "")
}
```

Predict the output. What value does every field of `var p Point` have? Which fields print as empty, and what does `%+v` add?

Run it: `go run ./topics/structs-and-methods/01-zero-value-struct`

<details markdown="1">
<summary>Answer</summary>

```text
{0 0  []}
{X:0 Y:0 Label: Tags:[]}
true true
```

**Explanation**

- A `var` struct has every field set to its zero value: `0` for numbers, `""` for strings and `nil` for slices.
- The empty `Label` prints as nothing, so there are two spaces between the `0` and the `[]`.
- `%+v` prints the field names too. A nil slice prints as `[]`.
- You do not need a constructor for a usable struct, as long as the zero value makes sense for every field.

</details>
