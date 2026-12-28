# 01 — Deferred calls run last in, first out

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/01-defer-lifo) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/01-defer-lifo/main.go)

## Question

```go
func main() {
	fmt.Println("start")
	for i := 1; i <= 3; i++ {
		defer fmt.Println("deferred", i)
	}
	fmt.Println("end")
}
```

Predict every line the program prints. In what order do the deferred calls run?

Run it: `go run ./topics/errors-and-defer/01-defer-lifo`

<details markdown="1">
<summary>Answer</summary>

```text
start
end
deferred 3
deferred 2
deferred 1
```

**Explanation**

- A `defer` does not run its call right away. It saves the call and runs it when the surrounding function returns.
- Saved calls run in reverse order of the `defer` statements, like a stack. The last one deferred runs first.
- The `defer` runs after `end`, because `main` returns after the last `Println`.

</details>
