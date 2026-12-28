# 07 — A lazy value

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/07-lazy-value) · [waitgroup.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/07-lazy-value/waitgroup.go) · [waitgroup_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/07-lazy-value/waitgroup_test.go)

## Task

In `waitgroup.go`, the `Lazy` type holds a function. Implement its `Get` method so that:

- The first call to `Get` runs the function and returns its result.
- Every later call returns the same result, without running the function again.
- Many goroutines may call `Get` at the same time. The function still runs only once, and every caller gets the same value.

Do not change `NewLazy` or the method signature.

## Run the tests

```bash
go test ./topics/concurrency/waitgroup/07-lazy-value
```

The tests fail until you implement `Get`.

## Hints

- `sync.Once` does exactly this: `once.Do(f)` runs `f` once, and every caller waits until it has finished.
- You need to store the result somewhere, so that later calls can return it.
- Remember to add a `sync.Once` and a result field to the struct. The stub has only the function.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Do` is the only place the function runs. A caller that arrives while the first one is still running waits, so no caller sees an empty result.
- The result is stored in `val` inside the `Do` call. After `Do` returns, every caller reads the same stored value.
- The struct holds a `sync.Once`, so it must not be copied after first use. `NewLazy` returns a pointer for that reason.

```go
type Lazy struct {
	once sync.Once
	f    func() int
	val  int
}

func (l *Lazy) Get() int {
	l.once.Do(func() {
		l.val = l.f()
	})
	return l.val
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/waitgroup/07-lazy-value`.

</details>
