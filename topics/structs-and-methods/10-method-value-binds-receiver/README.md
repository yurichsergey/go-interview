# 10 — Method values capture the receiver

**Difficulty:** Hard · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/10-method-value-binds-receiver) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/10-method-value-binds-receiver/main.go)

## Question

```go
type Temp struct{ C int }

func (t Temp) Show() string { return fmt.Sprintf("%dC", t.C) }
func (t *Temp) Set(c int)   { t.C = c }

func main() {
	t := Temp{C: 10}
	show := t.Show
	set := t.Set
	set(25)
	fmt.Println(show(), t.Show())
}
```

Predict the output. A method value such as `t.Show` is evaluated when the statement runs. Does `show` see the change that `set` makes later?

Run it: `go run ./topics/structs-and-methods/10-method-value-binds-receiver`

<details markdown="1">
<summary>Answer</summary>

```text
10C 25C
```

**Explanation**

- `show := t.Show` evaluates the receiver now. `Show` has a value receiver, so Go copies `t` (with `C == 10`) into the method value.
- `set := t.Set` evaluates the receiver now too. `Set` has a pointer receiver, so Go stores `&t` in the method value.
- `set(25)` changes `t` through the pointer. The copy inside `show` still has `C == 10`, so `show()` prints `10C`.
- `t.Show()` is called after the change, so it prints `25C`.

</details>
