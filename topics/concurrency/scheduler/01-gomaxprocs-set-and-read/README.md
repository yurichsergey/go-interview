# 01 — Setting GOMAXPROCS

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/01-gomaxprocs-set-and-read) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/01-gomaxprocs-set-and-read/main.go)

## Question

```go
func main() {
	old := runtime.GOMAXPROCS(2)
	fmt.Println(runtime.GOMAXPROCS(0))

	runtime.GOMAXPROCS(old)
	fmt.Println(runtime.GOMAXPROCS(0) == old)
}
```

Predict the output. What does `runtime.GOMAXPROCS(0)` return? What does setting the value return?

Run it: `go run ./topics/concurrency/scheduler/01-gomaxprocs-set-and-read`

<details markdown="1">
<summary>Answer</summary>

```text
2
true
```

**Explanation**

- `GOMAXPROCS(n)` sets how many Ps (processor slots) the runtime uses. At most that many goroutines run Go code at the same time. It returns the previous value.
- Passing `0` changes nothing. It only reads the current value.
- The default comes from the machine, but a program can always change it. The program here does not depend on the CPU count, because it sets the value itself.
- Changing the value stops the world for a moment, so do it once at the start, not in a hot loop.

</details>
