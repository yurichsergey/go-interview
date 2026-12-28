# 07 — Method expressions turn methods into functions

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/07-method-expression) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/07-method-expression/main.go)

## Question

```go
type Point struct{ X, Y int }

func (p Point) Sum() int { return p.X + p.Y }

func (p *Point) Scale(k int) {
	p.X *= k
	p.Y *= k
}

func main() {
	f := Point.Sum
	fmt.Println(f(Point{2, 3}))

	g := (*Point).Scale
	p := Point{1, 2}
	g(&p, 10)
	fmt.Println(p.Sum())

	fmt.Printf("%T\n", f)
}
```

Predict the three lines. `Point.Sum` is a method expression, not a method value. What does it take as its first argument? What is the type of `f`?

Run it: `go run ./topics/closures-and-functions/07-method-expression`

<details markdown="1">
<summary>Answer</summary>

```text
5
30
func(main.Point) int
```

**Explanation**

- A method expression `T.Method` is a function whose first parameter is the receiver. `Point.Sum` has type `func(Point) int`.
- For a pointer method, the expression is `(*Point).Scale`, with the receiver as a `*Point` argument. So `g(&p, 10)` scales `p` to `(10, 20)`, and `p.Sum()` is `30`.
- The `%T` output shows the signature with the receiver as the first parameter.
- Method expressions are handy when a function type is needed, such as in a table of operations or a `sort` comparison.

</details>
