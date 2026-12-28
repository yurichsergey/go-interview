# 04 — `any` holds any type

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/04-any-and-type-names) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/04-any-and-type-names/main.go)

## Question

```go
func main() {
	values := []any{42, "go", 3.5, []int{1, 2}, map[string]int{"a": 1}, nil, true}
	for _, v := range values {
		fmt.Printf("%T %v\n", v, v)
	}
}
```

Predict every line the program prints. What does `%T` print for `nil`?

Run it: `go run ./topics/interfaces/04-any-and-type-names`

<details markdown="1">
<summary>Answer</summary>

```text
int 42
string go
float64 3.5
[]int [1 2]
map[string]int map[a:1]
<nil> <nil>
bool true
```

**Explanation**

- `any` is an alias for `interface{}`. It has no methods, so every type satisfies it.
- Untyped numeric constants get their default type: `42` is `int` and `3.5` is `float64`.
- A `nil` in an `any` has no dynamic type, so `%T` prints `<nil>`.

</details>
