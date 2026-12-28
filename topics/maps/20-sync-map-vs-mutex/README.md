# 20 — A cache with a mutex, and when to use `sync.Map`

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/20-sync-map-vs-mutex) · [maps.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/20-sync-map-vs-mutex/maps.go) · [maps_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/20-sync-map-vs-mutex/maps_test.go)

## Task

A plain map is not safe for concurrent use (see exercise 19). In `maps.go`, build a string cache that is safe to share between goroutines, using a `sync.Mutex` around a `map[string]string`:

- `NewCache() *Cache` — return an empty cache.
- `(*Cache) Set(key, value string)` — store a value, replacing any old one.
- `(*Cache) Get(key string) (string, bool)` — return the value and whether it was found.
- `(*Cache) Delete(key string)` — remove a key. Deleting a missing key does nothing.
- `(*Cache) GetOrCompute(key string, compute func() string) string` — return the stored value. If the key is missing, call `compute`, store its result and return it. Call `compute` while holding the lock, so it runs at most once per key.

Do not change the function signatures.

## Run the tests

```bash
go test ./topics/maps/20-sync-map-vs-mutex
go test -race ./topics/maps/20-sync-map-vs-mutex
```

The tests fail until you implement the methods.

## Hints

- Lock at the start of each method and unlock with `defer`.
- Create the map in `NewCache`. Writing to a `nil` map panics (see exercise 02).
- For `GetOrCompute`, check and store under the same lock. Checking, unlocking, computing and then locking again lets two goroutines both compute the value.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Every method takes the same lock, so reads and writes never overlap. `go test -race` reports a data race if you forget a lock.
- `GetOrCompute` holds the lock across both the lookup and the store. If two goroutines ask for the same missing key, the second one waits and then finds the value the first one stored.
- The `Cache` type has one mutex for the whole map. That is simple and correct, but every operation waits for every other one.

**`sync.Map` or a mutex?**

- `sync.Map` is built for two patterns: a key is written once and then read many times, or different goroutines work on mostly separate keys. In those cases it avoids lock contention.
- A mutex around a normal map is usually the better default. It is type-safe (`map[string]string`, not `any`), it has `len`, it is easy to reason about, and it supports compound operations like `GetOrCompute` in one critical section.
- `sync.Map` has no compound "get or compute". `LoadOrStore` takes the value as an argument, so you compute it before the call, and several goroutines can all compute it.
- Measure before you pick `sync.Map`. For most code, a mutex is fast enough and clearer.

```go
type Cache struct {
	mu   sync.Mutex
	data map[string]string
}

func NewCache() *Cache {
	return &Cache{data: make(map[string]string)}
}

func (c *Cache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = value
}

func (c *Cache) Get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.data[key]
	return v, ok
}

func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, key)
}

func (c *Cache) GetOrCompute(key string, compute func() string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.data[key]; ok {
		return v
	}
	v := compute()
	c.data[key] = v
	return v
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/maps/20-sync-map-vs-mutex`.

</details>
