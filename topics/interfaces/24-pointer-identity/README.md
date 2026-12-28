# 24 — Interface equality and map keys

**Difficulty:** Hard · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/24-pointer-identity) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/24-pointer-identity/main.go)

## Question

```go
type T struct{ n int }

func main() {
	a, b := &T{1}, &T{1}
	var x, y any = a, b
	fmt.Println(x == y, *a == *b)

	var u, v any = T{1}, T{1}
	fmt.Println(u == v)

	m := map[any]string{T{1}: "value", a: "pointer"}
	fmt.Println(m[T{1}], m[a], m[b] == "")
}
```

Predict every line the program prints.

Run it: `go run ./topics/interfaces/24-pointer-identity`

<details markdown="1">
<summary>Answer</summary>

```text
false true
true
value pointer true
```

**Explanation**

- Two pointers are equal only when they point to the same object. `a` and `b` point to different `T` values, so `x == y` is `false`, even though `*a == *b` is `true`.
- Two interfaces holding equal struct values are equal. `u` and `v` both hold `T{1}`.
- A map with `any` keys uses the same equality. `T{1}` finds the first entry by value. `a` finds the second by pointer identity. `b` is a different pointer, so `m[b]` is missing and returns `""`.

</details>
