# 14 — Atomic maximum

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/14-atomic-max) · [mutex.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/14-atomic-max/mutex.go) · [mutex_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/14-atomic-max/mutex_test.go)

## Task

In `mutex.go`, implement:

- `AtomicMax(v *atomic.Int64, x int64)` — set `*v` to `x` if `x` is greater than the current value. If `x` is not greater, leave `*v` alone. Many goroutines may call it at once, and the final value must be the largest value that was passed in.

Do not use a mutex. Use a compare-and-swap loop: read the current value, return if `x` is not larger, and otherwise try to swap in `x`. If the swap fails, another goroutine changed the value, so read it again and retry.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/mutex/14-atomic-max
```

The tests fail until you implement the function.

## Hints

- `v.Load()` reads the value. `v.CompareAndSwap(old, new)` swaps only if the value is still `old`.
- The loop only needs to stop in two cases: `x` is not larger than what it read, or the swap worked.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each try reads the current value, and the swap succeeds only if nobody has changed it since. If another goroutine stored a larger value in between, the swap fails and the loop reads the new value.
- The loop ends in one of two ways: `x` is not larger than the value now, so nothing needs to change, or the swap worked. Either way the final value is never smaller than any `x` passed in.
- This is a lock-free update. No goroutine waits for another to release a lock, but a goroutine can retry many times under heavy contention.

```go
func AtomicMax(v *atomic.Int64, x int64) {
	for {
		cur := v.Load()
		if x <= cur {
			return
		}
		if v.CompareAndSwap(cur, x) {
			return
		}
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/mutex/14-atomic-max`.

</details>
