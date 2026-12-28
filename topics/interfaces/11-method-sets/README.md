# 11 — Method sets: value and pointer receivers

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/11-method-sets) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/11-method-sets/main.go)

## Question

```go
type Incrementer interface {
	Inc()
}

type Count struct{ n int }

func (c *Count) Inc()    { c.n++ }
func (c Count) Get() int { return c.n }

func main() {
	var c Count
	c.Inc()
	c.Inc()
	fmt.Println(c.Get())

	var i Incrementer = &c
	i.Inc()
	fmt.Println(c.n)

	_, ok := any(c).(Incrementer)
	fmt.Println("Count implements Incrementer:", ok)

	_, ok = any(&c).(Incrementer)
	fmt.Println("*Count implements Incrementer:", ok)
}
```

Predict every line the program prints.

Run it: `go run ./topics/interfaces/11-method-sets`

<details markdown="1">
<summary>Answer</summary>

```text
2
3
Count implements Incrementer: false
*Count implements Incrementer: true
```

**Explanation**

- `c.Inc()` works on the variable `c` because Go takes its address automatically (`(&c).Inc()`). The variable is addressable.
- The method set of a value type `Count` contains only the value-receiver methods (`Get`). The method set of `*Count` contains both `Inc` and `Get`.
- So `Count` does not satisfy `Incrementer` (which needs `Inc`), but `*Count` does. Storing `c` in an `Incrementer` is a compile error, which is why the program uses an `any` assertion to check.

</details>
