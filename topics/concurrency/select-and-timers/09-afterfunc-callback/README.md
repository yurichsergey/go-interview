# 09 — AfterFunc runs a function in its own goroutine

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/09-afterfunc-callback) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/09-afterfunc-callback/main.go)

## Question

```go
func main() {
	done := make(chan string)
	time.AfterFunc(time.Millisecond, func() {
		done <- "callback"
	})
	fmt.Println(<-done)
}
```

Predict the output. `time.AfterFunc` does not send on a channel. It runs a function after a delay. Which goroutine runs that function, and does the program wait for it?

Run it: `go run ./topics/concurrency/select-and-timers/09-afterfunc-callback`

<details markdown="1">
<summary>Answer</summary>

```text
callback
```

**Explanation**

- `AfterFunc` runs its function in a new goroutine once the delay has passed. The callback is not run on the goroutine that called `AfterFunc`.
- The callback sends on `done`, and `main` waits on `<-done`, so the program waits for it. Without the receive, `main` could exit before the callback ran.
- `AfterFunc` returns a `*Timer`, which you can `Stop` to cancel the call if it has not run yet.
- Use `AfterFunc` for "run this later" work, and a channel timer when you want to select on the time.

</details>
