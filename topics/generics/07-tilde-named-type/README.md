# 07 — The ~ in a constraint accepts named types

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/07-tilde-named-type) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/07-tilde-named-type/main.go)

## Question

```go
type Celsius float64

type Float interface {
	~float32 | ~float64
}

func Average[T Float](xs []T) T {
	var sum T
	for _, x := range xs {
		sum += x
	}
	return sum / T(len(xs))
}

func main() {
	temps := []Celsius{20, 25, 30}
	avg := Average(temps)
	fmt.Printf("%.1f %T\n", avg, avg)
	fmt.Println(Average([]float32{1, 2}))
}
```

Predict the two lines. `Celsius` is a new type, not `float64`. Does `Float` accept it? What is the type of `avg`?

Run it: `go run ./topics/generics/07-tilde-named-type`

<details markdown="1">
<summary>Answer</summary>

```text
25.0 main.Celsius
1.5
```

**Explanation**

- `~float64` matches every type whose underlying type is `float64`. `Celsius` has underlying type `float64`, so it satisfies `Float`.
- Without the `~`, only the exact type `float64` would match, and `Average(temps)` would not compile.
- `T` is `Celsius`, so `avg` is a `Celsius`. The `%T` verb shows `main.Celsius`, not `float64`.
- `T(len(xs))` converts the count to the type parameter. Converting is allowed because every type in the set is numeric.

</details>
