# 07 — Comparing interface values

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/07-comparing-interfaces) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/07-comparing-interfaces/main.go)

## Question

```go
func main() {
	var a, b any = 1, 1
	fmt.Println(a == b)

	var c any = int64(1)
	fmt.Println(a == c)

	var d any = "1"
	fmt.Println(a == d)

	defer func() {
		fmt.Println("recovered:", recover())
	}()
	var s1, s2 any = []int{1}, []int{1}
	fmt.Println(s1 == s2)
	fmt.Println("not reached")
}
```

Predict every line the program prints.

Run it: `go run ./topics/interfaces/07-comparing-interfaces`

<details markdown="1">
<summary>Answer</summary>

```text
true
false
false
recovered: runtime error: comparing uncomparable type []int
```

**Explanation**

- Two interface values are equal when both their dynamic types and their values are equal.
- `1` (an `int`) and `int64(1)` have the same value but different dynamic types, so they are not equal.
- Comparing two interfaces that hold an uncomparable type (a slice, map or func) panics at run time. The compiler cannot catch this, because the types are only known at run time.
- Fix: do not compare such values with `==`. Use `reflect.DeepEqual` or compare the contents yourself.

</details>
