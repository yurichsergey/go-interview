# 11 — A deep recursion in a goroutine

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/11-deep-stack-in-goroutine) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/11-deep-stack-in-goroutine/main.go)

## Question

```go
func sum(n int) int {
	if n == 0 {
		return 0
	}
	return n + sum(n-1)
}

func main() {
	result := make(chan int)
	go func() {
		result <- sum(100000)
	}()
	fmt.Println(<-result)
}
```

Predict the output. A goroutine starts with a very small stack. Does a recursion 100000 calls deep fail?

Run it: `go run ./topics/concurrency/scheduler/11-deep-stack-in-goroutine`

<details markdown="1">
<summary>Answer</summary>

```text
5000050000
```

**Explanation**

- Each goroutine starts with a small stack, a few kilobytes. When a function needs more space, the runtime allocates a bigger stack and copies the frames into it. The program does nothing for this.
- Here the recursion is 100000 calls deep, which needs a few megabytes of stack. The result is `100000 * 100001 / 2 = 5000050000`.
- The stack limit is 1 GB on 64-bit systems. A program only hits it with a much deeper recursion, and then it fails with `goroutine stack exceeds 1000000000-byte limit`.
- When a goroutine stops needing its big stack, the garbage collector can shrink it again.
- Stack growth is why goroutines are cheap: they do not reserve a fixed megabyte of stack the way OS threads often do.

</details>
