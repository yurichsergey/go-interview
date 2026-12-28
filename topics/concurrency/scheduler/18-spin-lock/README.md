# 18 — A spin lock

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/18-spin-lock) · [scheduler.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/18-spin-lock/scheduler.go) · [scheduler_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/18-spin-lock/scheduler_test.go)

## Task

In `scheduler.go`, implement a lock that waits by polling instead of parking the goroutine.

- `(l *SpinLock) Lock()` — block until the lock is free, then take it. Use an atomic compare-and-swap in a loop, and call `runtime.Gosched()` between tries.
- `(l *SpinLock) Unlock()` — release the lock.

The zero value of `SpinLock` is an unlocked lock, so `var l SpinLock` is ready to use.

Do not change the signatures.

## Run the tests

```bash
go test ./topics/concurrency/scheduler/18-spin-lock
```

The tests fail until you implement the methods. Check your code with the race detector too: `go test -race`.

## Hints

- Use an `atomic.Bool`. `CompareAndSwap(false, true)` takes the lock only when it is free, and reports whether it did.
- `Unlock` stores `false`.
- Without `runtime.Gosched()`, a waiting goroutine spins without letting the holder run, which is slow when there is one P.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `CompareAndSwap` checks and sets the flag in one atomic step, so two goroutines cannot both take the lock.
- Atomic operations also order memory. Writes made under the lock before `Unlock` are visible to the next goroutine that gets the lock, so the counter in the test is correct, and the race detector agrees.
- A spin lock is only a good idea when the wait is very short, such as protecting a few instructions. For longer waits, use `sync.Mutex`, which parks the goroutine instead of spinning. The mutex chapter covers it.

```go
type SpinLock struct {
	state atomic.Bool
}

func (l *SpinLock) Lock() {
	for !l.state.CompareAndSwap(false, true) {
		runtime.Gosched()
	}
}

func (l *SpinLock) Unlock() {
	l.state.Store(false)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/scheduler/18-spin-lock`.

</details>
