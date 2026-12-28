# 09 — Retry until the call succeeds

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/09-retry-count) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/09-retry-count/main.go)

## Question

```go
func flaky(attempt int) error {
	if attempt < 3 {
		return fmt.Errorf("attempt %d failed", attempt)
	}
	return nil
}

func main() {
	for attempt := 1; ; attempt++ {
		err := flaky(attempt)
		if err == nil {
			fmt.Println("ok after", attempt)
			return
		}
		fmt.Println(err)
	}
}
```

Predict the three lines. The loop has no upper limit. At which attempt does `flaky` succeed?

Run it: `go run ./topics/concurrency/patterns/09-retry-count`

<details markdown="1">
<summary>Answer</summary>

```text
attempt 1 failed
attempt 2 failed
ok after 3
```

**Explanation**

- The loop tries again after each error, and stops on the first success.
- `flaky` fails for attempts 1 and 2, and succeeds on 3, so the output shows two failures and then the success.
- A loop with no limit is risky in production, because a permanent error retries forever. Add a maximum number of attempts, and a delay between them, as in the retry exercises of the closures topic and this chapter.

</details>
