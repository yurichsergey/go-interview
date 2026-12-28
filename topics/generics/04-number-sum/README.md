# 04 — A constraint that allows +

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/04-number-sum) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/04-number-sum/main.go)

## Question

```go
type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](xs ...T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	fmt.Println(Sum(1, 2, 3))
	fmt.Println(Sum(0.5, 0.25))
	fmt.Printf("%T\n", Sum[int64](4, 5))
}
```

Predict the three lines. Why does `+=` compile for `T`? What type does `Sum[int64](4, 5)` return?

Run it: `go run ./topics/generics/04-number-sum`

<details markdown="1">
<summary>Answer</summary>

```text
6
0.75
int64
```

**Explanation**

- `+=` compiles only because every type in the `Number` union supports `+`. Without the constraint, the compiler rejects the operation.
- The `~` means "any type whose underlying type is this", so a named type such as `type Cents int64` also satisfies `Number`.
- `Sum(1, 2, 3)` infers `T` as `int`. `Sum(0.5, 0.25)` infers `float64`, and prints `0.75`.
- `Sum[int64](4, 5)` forces `T` to `int64`, which the `%T` verb confirms.

</details>
