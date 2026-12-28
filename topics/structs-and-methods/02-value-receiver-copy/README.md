# 02 — Value receivers get a copy

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/02-value-receiver-copy) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/02-value-receiver-copy/main.go)

## Question

```go
type Counter struct{ N int }

func (c Counter) IncValue()    { c.N++ }
func (c *Counter) IncPointer() { c.N++ }

func main() {
	c := Counter{}
	c.IncValue()
	fmt.Println("after value receiver:", c.N)
	c.IncPointer()
	fmt.Println("after pointer receiver:", c.N)
	c.IncPointer()
	c.IncValue()
	fmt.Println("final:", c.N)
}
```

Predict every line the program prints. Which method changes `c`, and which one changes only its own copy?

Run it: `go run ./topics/structs-and-methods/02-value-receiver-copy`

<details markdown="1">
<summary>Answer</summary>

```text
after value receiver: 0
after pointer receiver: 1
final: 2
```

**Explanation**

- A method with a value receiver (`c Counter`) gets a copy of the struct. `c.N++` changes the copy, and the caller never sees it.
- A method with a pointer receiver (`c *Counter`) gets the address of the caller's struct, so `c.N++` changes the original.
- `c.IncValue()` runs without effect, so `c.N` is still `0`. Then two calls to `IncPointer` make it `2`.
- A rule of thumb: if the method must change the struct, or the struct is large, use a pointer receiver. Use one kind of receiver for all methods of a type, so the type is consistent.

</details>
