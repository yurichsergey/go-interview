# 10 — A send case in select

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/10-select-send-case) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/10-select-send-case/main.go)

## Question

```go
func main() {
	out := make(chan int, 1)

	select {
	case out <- 1:
		fmt.Println("sent")
	default:
		fmt.Println("full")
	}

	select {
	case out <- 2:
		fmt.Println("sent")
	default:
		fmt.Println("full")
	}
}
```

Predict the two lines. `select` cases can be sends as well as receives. The channel holds one value. What happens on the second send?

Run it: `go run ./topics/concurrency/select-and-timers/10-select-send-case`

<details markdown="1">
<summary>Answer</summary>

```text
sent
full
```

**Explanation**

- A send case is ready when the channel can take the value. The buffer has room for one value, so the first send succeeds.
- The buffer is now full, so the second send is not ready, and `default` runs.
- A send case with `default` is a non-blocking send. It drops the value, or handles the failure, instead of waiting.
- Use it when a slow consumer should not stop the producer, such as a metrics channel that can lose samples.

</details>
