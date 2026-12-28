# 06 — Run only if the lock is free

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/06-try-with-lock) · [mutex.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/06-try-with-lock/mutex.go) · [mutex_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/06-try-with-lock/mutex_test.go)

## Task

In `mutex.go`, implement:

- `TryWithLock(mu *sync.Mutex, f func()) bool` — if `mu` is free, take it, call `f`, release it, and return `true`. If `mu` is already held, do not call `f`, do not wait, and return `false`.

Do not change the signature. Release the lock even if `f` panics.

## Run the tests

```bash
go test ./topics/concurrency/mutex/06-try-with-lock
```

The tests fail until you implement the function.

## Hints

- `mu.TryLock()` takes the lock if it is free, and returns `false` without waiting if it is not.
- Once you have the lock, `defer mu.Unlock()` before you call `f`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `TryLock` never waits. That lets the function skip the work when another goroutine is using the lock, instead of blocking.
- The `defer` releases the lock even if `f` panics, so the lock cannot be left held by a crashed call.
- Use this when skipping is acceptable, for example a periodic cleanup that can wait for the next tick. Do not use it to busy-wait for a lock.

```go
func TryWithLock(mu *sync.Mutex, f func()) bool {
	if !mu.TryLock() {
		return false
	}
	defer mu.Unlock()
	f()
	return true
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/mutex/06-try-with-lock`.

</details>
