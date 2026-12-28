# 17 — Share one call between concurrent callers

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/17-singleflight-group) · [patterns.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/17-singleflight-group/patterns.go) · [patterns_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/17-singleflight-group/patterns_test.go)

## Task

Many requests for the same expensive value at the same time should make one call, not many. In `patterns.go`, implement `(g *Group) Do(key string, fn func() int) int`:

- If no call with `key` is running, run `fn`, and return its result.
- If a call with `key` is already running, wait for it, and return the same result. `fn` is not run again.
- Different keys do not wait for each other.
- Once a call finishes, a later call with the same key runs `fn` again. The group only shares calls that overlap in time.

The `Group` struct is empty in the stub. Add the fields you need in the stub file. Do not change the names or signatures.

## Run the tests

```bash
go test -race ./topics/concurrency/patterns/17-singleflight-group
```

The tests fail until you implement the method.

## Hints

- A map from key to an in-flight call, guarded by a `sync.Mutex`, is the core of the design.
- A call holds a `sync.WaitGroup`, so later callers can wait for it, and the result.
- Remove the key from the map after the call finishes, so a later call starts a new one.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The map is guarded by the mutex, so two callers cannot both decide to start a call for one key.
- The first caller creates the call, registers it, and unlocks before it runs `fn`. Other callers see the entry and wait on the `WaitGroup` without holding the lock.
- After `fn` returns, the entry is removed under the lock. A new call for the same key after that starts fresh, so results are not cached forever.
- This is the idea behind `golang.org/x/sync/singleflight`, the standard tool for this problem. It suppresses duplicate work, which protects a backend from a burst of identical requests.

```go
type call struct {
	wg  sync.WaitGroup
	val int
}

type Group struct {
	mu    sync.Mutex
	calls map[string]*call
}

func (g *Group) Do(key string, fn func() int) int {
	g.mu.Lock()
	if g.calls == nil {
		g.calls = make(map[string]*call)
	}
	if c, ok := g.calls[key]; ok {
		g.mu.Unlock()
		c.wg.Wait()
		return c.val
	}

	c := new(call)
	c.wg.Add(1)
	g.calls[key] = c
	g.mu.Unlock()

	c.val = fn()
	c.wg.Done()

	g.mu.Lock()
	delete(g.calls, key)
	g.mu.Unlock()
	return c.val
}
```

The same code is in `solution.go`. Check it with `go test -race -tags solution ./topics/concurrency/patterns/17-singleflight-group`.

</details>
