# 03 — Calling a pointer method on a variable

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/03-addressable-auto-address) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/03-addressable-auto-address/main.go)

## Question

```go
type Stack struct{ items []int }

func (s *Stack) Push(v int) { s.items = append(s.items, v) }
func (s Stack) Len() int    { return len(s.items) }

func main() {
	var s Stack
	s.Push(1)
	s.Push(2)
	fmt.Println(s.Len())

	ptr := &s
	ptr.Push(3)
	fmt.Println(ptr.Len(), s.Len())

	fmt.Println(Stack{items: []int{9}}.Len())
}
```

Predict the output. Why can `s.Push(1)` take `&s` on your behalf? Would `Stack{}.Push(4)` compile?

Run it: `go run ./topics/structs-and-methods/03-addressable-auto-address`

<details markdown="1">
<summary>Answer</summary>

```text
2
3 3
1
```

**Explanation**

- `s.Push(1)` is shorthand for `(&s).Push(1)`. Go takes the address for you, but only when the value is addressable, such as a variable.
- `ptr.Len()` works through a pointer too. A value method called on a pointer copies the struct it points to.
- `Stack{}.Push(4)` does not compile. A composite literal is not addressable, so there is no address to pass to a pointer method. `Stack{}.Len()` compiles, because a value receiver needs no address.

</details>
