# 01 — main exit ends the program

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/01-main-exit-kills-goroutines) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/01-main-exit-kills-goroutines/main.go)

## Question

```go
func main() {
	go func() {
		select {} // blocks forever
	}()
	fmt.Println("main starts")
	fmt.Println("main returns")
}
```

Predict every line the program prints. Does the goroutine keep the program alive?

Run it: `go run ./topics/concurrency/goroutines/01-main-exit-kills-goroutines`

<details markdown="1">
<summary>Answer</summary>

```text
main starts
main returns
```

**Explanation**

- The program ends when `main` returns. It does not wait for other goroutines.
- The goroutine blocks forever, but that does not stop the program. A block only matters if `main` is also waiting, which would make a deadlock.
- If `main` needs a goroutine's work to finish, it must wait for it (for example with a `sync.WaitGroup`, as the next exercises do).

</details>
