# 02 — An interface holds a copy of a value

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/02-interface-holds-a-copy) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/02-interface-holds-a-copy/main.go)

## Question

```go
type Counter struct{ n int }

func (c Counter) Value() int { return c.n }

func main() {
	c := Counter{n: 1}
	var v interface{ Value() int } = c // the interface gets a copy of c
	c.n = 99
	fmt.Println(c.Value(), v.Value())

	p := &c
	var pv interface{ Value() int } = p // the interface holds the pointer
	c.n = 7
	fmt.Println(pv.Value())
}
```

Predict every line the program prints.

Run it: `go run ./topics/interfaces/02-interface-holds-a-copy`

<details markdown="1">
<summary>Answer</summary>

```text
99 1
7
```

**Explanation**

- Assigning a struct value to an interface copies it. `v` keeps the `n` that `c` had at that moment, which is `1`.
- Assigning a pointer copies the pointer, not the struct. `pv` and `p` point at the same `Counter`, so it sees `7`.
- Choose a pointer receiver or a pointer in the interface when all callers must see the same state.

</details>
