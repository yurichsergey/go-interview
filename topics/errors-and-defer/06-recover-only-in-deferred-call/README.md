# 06 — recover works only when called by the deferred function

**Difficulty:** Hard · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/06-recover-only-in-deferred-call) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/06-recover-only-in-deferred-call/main.go)

## Question

```go
func helper() {
	if r := recover(); r != nil {
		fmt.Println("helper recovered:", r)
	}
}

func run() {
	defer helper()
	panic("first")
}

func runIndirect() {
	defer func() {
		helper()
	}()
	panic("second")
}

func main() {
	run()
	fmt.Println("run returned")

	func() {
		defer func() {
			fmt.Println("outer recovered:", recover())
		}()
		runIndirect()
	}()
	fmt.Println("done")
}
```

Predict the four lines. In `run`, `helper` is the deferred call itself. In `runIndirect`, a deferred closure calls `helper`. Does `recover` work in both?

Run it: `go run ./topics/errors-and-defer/06-recover-only-in-deferred-call`

<details markdown="1">
<summary>Answer</summary>

```text
helper recovered: first
run returned
outer recovered: second
done
```

**Explanation**

- `recover` stops a panic only when it is called directly by a deferred function. In `run`, `helper` is the deferred function, so its `recover` call works.
- In `runIndirect`, the deferred function is the closure. It calls `helper`, and `helper`'s `recover` is not called directly by the deferred function. So it returns `nil`, and `helper` prints nothing.
- The panic keeps going up the stack, and the outer deferred function (which calls `recover` directly) catches it.
- Keep the `recover` call in the function that the `defer` names, or in a closure that the `defer` runs directly.

</details>
