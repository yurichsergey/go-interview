# 16 — A token-bucket rate limiter

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/16-rate-limiter) · [mutex.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/16-rate-limiter/mutex.go) · [mutex_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/16-rate-limiter/mutex_test.go)

## Task

In `mutex.go`, implement a token-bucket rate limiter. A bucket holds up to `burst` tokens. Tokens are added at `ratePerSecond` per second, up to the bucket's size. Each allowed call uses one token.

- `NewLimiter(ratePerSecond float64, burst int, start time.Time) *Limiter` — return a limiter that starts with a full bucket, and that counts time from `start`.
- `(l *Limiter) Allow(now time.Time) bool` — add the tokens earned since the last call, up to `burst`. If at least one token is available, use it and return `true`. Otherwise return `false`.

The time is passed in, so the tests can control it. A call with a `now` that is earlier than the last one must not add tokens. The limiter must be safe for concurrent use: protect its state with a `sync.Mutex`.

Do not change the signatures.

## Run the tests

```bash
go test ./topics/concurrency/mutex/16-rate-limiter
```

The tests fail until you implement the methods. Check your code with the race detector too: `go test -race`.

## Hints

- Store the tokens as a `float64`. Fractions of a token add up across calls.
- Add `now.Sub(last).Seconds() * rate` to the tokens, and cap the result at `burst` with `min`.
- Move `last` forward only when `now` is after it. That way a call with an earlier time cannot add tokens.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Tokens are refilled lazily: nothing runs in the background. Each call adds the tokens for the time since the last refill, so the bucket is always up to date when it is used.
- Keeping tokens as a `float64` lets a slow rate add up correctly over many calls. With whole numbers, a rate of one token per 300 ms would never refill.
- Taking the time as a parameter makes the limiter easy to test. The production caller passes `time.Now()`.
- The mutex covers the whole check-and-take, so two goroutines cannot both spend the last token.

```go
type Limiter struct {
	mu     sync.Mutex
	rate   float64 // tokens added per second
	burst  float64 // most tokens the bucket holds
	tokens float64
	last   time.Time
}

func NewLimiter(ratePerSecond float64, burst int, start time.Time) *Limiter {
	return &Limiter{
		rate:   ratePerSecond,
		burst:  float64(burst),
		tokens: float64(burst),
		last:   start,
	}
}

func (l *Limiter) Allow(now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.After(l.last) {
		l.tokens = min(l.burst, l.tokens+now.Sub(l.last).Seconds()*l.rate)
		l.last = now
	}
	if l.tokens < 1 {
		return false
	}
	l.tokens--
	return true
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/mutex/16-rate-limiter`.

</details>
