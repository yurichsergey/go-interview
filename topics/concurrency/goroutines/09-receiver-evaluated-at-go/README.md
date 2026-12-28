# 09 — A method value copies its receiver

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/09-receiver-evaluated-at-go) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/09-receiver-evaluated-at-go/main.go)

## Question

```go
type Counter struct{ n int }

func (c Counter) Print(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Print sees", c.n)
}

func main() {
	var wg sync.WaitGroup
	c := Counter{n: 1}

	wg.Add(1)
	go c.Print(&wg)
	c.n = 2

	wg.Wait()
	fmt.Println("main sees", c.n)
}
```

Predict every line the program prints.

Run it: `go run ./topics/concurrency/goroutines/09-receiver-evaluated-at-go`

<details markdown="1">
<summary>Answer</summary>

```text
Print sees 1
main sees 2
```

**Explanation**

- `Print` has a value receiver, so `go c.Print(&wg)` copies `c` when the `go` statement runs. The copy has `n == 1`.
- `c.n = 2` changes the original, not the copy the goroutine uses.
- If `Print` had a pointer receiver (`func (c *Counter) Print`), the goroutine would share `c` with `main`, and the output would be `Print sees 2`.

</details>
