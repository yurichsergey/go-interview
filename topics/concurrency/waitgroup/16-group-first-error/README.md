# 16 — A small errgroup

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/16-group-first-error) · [waitgroup.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/16-group-first-error/waitgroup.go) · [waitgroup_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/16-group-first-error/waitgroup_test.go)

## Task

`golang.org/x/sync/errgroup` runs several functions and reports an error. This is a small version without the context. In `waitgroup.go`, implement:

- `(*Group).Go(f func() error)` — run `f` in a new goroutine.
- `(*Group).Wait() error` — wait for every function started with `Go`. Return the first error reported, or `nil` if none failed. `Wait` must still wait for the others after a failure.

The zero value of `Group` must be ready to use. Do not change the signatures.

## Run the tests

```bash
go test ./topics/concurrency/waitgroup/16-group-first-error
```

The tests fail until you implement the methods.

## Hints

- `Group` needs a `sync.WaitGroup` to count the running functions, and a place to store the error.
- Keep only the first error. `sync.Once` is a good fit: `once.Do(func() { g.err = err })`.
- `Wait` should call the WaitGroup's `Wait` and then return the stored error.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The `sync.WaitGroup` makes `Wait` block until every function has returned, including those after a failure. That is what the spec asks for.
- `sync.Once` keeps the first error and ignores the rest. Without it, several goroutines could write `g.err` at the same time, which is a data race.
- The zero value works because `WaitGroup`, `Once` and the error field all have useful zero values. No constructor is needed.
- The `Group` must not be copied after first use, because the WaitGroup and Once would be copied with it. Use a pointer, as the methods do.

```go
type Group struct {
	wg      sync.WaitGroup
	errOnce sync.Once
	err     error
}

func (g *Group) Go(f func() error) {
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		if err := f(); err != nil {
			g.errOnce.Do(func() {
				g.err = err
			})
		}
	}()
}

func (g *Group) Wait() error {
	g.wg.Wait()
	return g.err
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/waitgroup/16-group-first-error`.

</details>
