# 12 — context.AfterFunc

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/12-afterfunc) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/12-afterfunc/main.go)

## Question

```go
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		fmt.Println("cleanup")
		close(done)
	})
	cancel()
	<-done
	fmt.Println("stop after run:", stop())

	ctx2, cancel2 := context.WithCancel(context.Background())
	stop2 := context.AfterFunc(ctx2, func() {
		fmt.Println("never printed")
	})
	fmt.Println("stopped:", stop2())
	cancel2()
	fmt.Println("done")
}
```

Predict every line the program prints. What does `stop` return once the function has started?

Run it: `go run ./topics/concurrency/context/12-afterfunc`

<details markdown="1">
<summary>Answer</summary>

```text
cleanup
stop after run: false
stopped: true
done
```

**Explanation**

- `context.AfterFunc(ctx, f)` runs `f` in its own goroutine after `ctx` is done. It is a way to attach cleanup to a context without a goroutine that waits on `Done`.
- The first `stop()` returns `false`, because `f` has already started. Calling it does not undo anything.
- The second `stop()` returns `true`, because it stopped `f` before the cancel. So `"never printed"` is never shown.
- `<-done` waits for the cleanup. Without it, `main` could finish before `f` runs.

</details>
