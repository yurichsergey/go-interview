# 13 — sync.OnceFunc and a panic

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/13-oncefunc-panic) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/13-oncefunc-panic/main.go)

## Question

```go
func main() {
	setup := sync.OnceFunc(func() {
		fmt.Println("setup runs")
		panic("config missing")
	})

	for range 2 {
		func() {
			defer func() {
				fmt.Println("recovered:", recover())
			}()
			setup()
		}()
	}
}
```

Predict every line the program prints. Does the second call run `setup` again?

Run it: `go run ./topics/concurrency/waitgroup/13-oncefunc-panic`

<details markdown="1">
<summary>Answer</summary>

```text
setup runs
recovered: config missing
recovered: config missing
```

**Explanation**

- The function runs only once, even though it panicked. The second call does not run it again.
- `sync.OnceFunc` remembers the panic, so every call to the returned function panics again with the same value. That is why the second line is also recovered.
- This matters for setup code that failed: callers see the same failure every time, rather than a half-initialized value.

</details>
