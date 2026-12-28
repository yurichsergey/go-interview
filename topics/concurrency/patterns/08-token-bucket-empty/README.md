# 08 — A bucket of tokens with select and default

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/08-token-bucket-empty) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/08-token-bucket-empty/main.go)

## Question

```go
func main() {
	tokens := make(chan struct{}, 2)
	tokens <- struct{}{}
	tokens <- struct{}{}

	for i := 1; i <= 3; i++ {
		select {
		case <-tokens:
			fmt.Println("got", i)
		default:
			fmt.Println("no token", i)
		}
	}
}
```

Predict the three lines. The channel holds two tokens and nothing refills it. What happens on the third attempt?

Run it: `go run ./topics/concurrency/patterns/08-token-bucket-empty`

<details markdown="1">
<summary>Answer</summary>

```text
got 1
got 2
no token 3
```

**Explanation**

- Each receive takes one token from the buffer. The first two attempts succeed.
- The buffer is now empty, so the third receive is not ready, and `default` runs instead of blocking.
- A real rate limiter adds tokens on a timer, so the bucket refills over time. Exercise 16 of the select chapter builds that style of timer.
- Using `default` turns "wait for a token" into "try for a token", which is the right choice when a caller should back off instead of waiting.

</details>
