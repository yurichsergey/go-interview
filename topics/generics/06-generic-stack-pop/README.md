# 06 — A generic stack and the zero value

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/06-generic-stack-pop) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/06-generic-stack-pop/main.go)

## Question

```go
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

func main() {
	var s Stack[string]
	s.Push("a")
	s.Push("b")

	v, ok := s.Pop()
	fmt.Println(v, ok)

	s.Pop()
	v, ok = s.Pop()
	fmt.Printf("%q %v\n", v, ok)
}
```

Predict the two lines. What is the last `Pop` result, when the stack is empty? Which value does `zero` hold?

Run it: `go run ./topics/generics/06-generic-stack-pop`

<details markdown="1">
<summary>Answer</summary>

```text
b true
"" false
```

**Explanation**

- The generic type `Stack[string]` has methods that work for any element type. The methods are written once and instantiated for `string`.
- The first `Pop` returns the last value pushed, `"b"`.
- The second `Pop` removes `"a"`, and the third finds the stack empty. It returns `zero`, which is `""` for a `string`, and `false`.
- Using `var zero T` lets the stack return a sensible empty value without knowing the element type.

</details>
