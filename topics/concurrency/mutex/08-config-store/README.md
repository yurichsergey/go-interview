# 08 — A read-mostly config store

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/08-config-store) · [mutex.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/08-config-store/mutex.go) · [mutex_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/08-config-store/mutex_test.go)

## Task

In `mutex.go`, implement a map of settings that many goroutines read and a few write. Use a `sync.RWMutex`, so readers can run at the same time.

- `NewConfigStore() *ConfigStore` — return an empty store.
- `(s *ConfigStore) Get(key string) (string, bool)` — return the value for `key`, and whether it was set.
- `(s *ConfigStore) Set(key, value string)` — store a value.
- `(s *ConfigStore) Snapshot() map[string]string` — return a copy of all the settings. Changing the copy must not change the store.

Do not change the signatures.

## Run the tests

```bash
go test ./topics/concurrency/mutex/08-config-store
```

The tests fail until you implement the methods. Check your code with the race detector too: `go test -race`.

## Hints

- `Get` and `Snapshot` take the read lock with `RLock`. `Set` takes the write lock with `Lock`.
- A map is a reference. `Snapshot` must copy every entry into a new map, or the caller would share the store's map.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Readers take `RLock`, so many `Get` calls can run at once. Only `Set` needs the exclusive `Lock`.
- `Snapshot` copies the map while it holds the read lock. The caller then gets a map that no other goroutine touches, so it can read it without a lock.
- Returning the store's own map would look like it works in tests, but then a caller changing the map would race with other readers. That is the mistake the copy avoids.

```go
type ConfigStore struct {
	mu     sync.RWMutex
	values map[string]string
}

func NewConfigStore() *ConfigStore {
	return &ConfigStore{values: make(map[string]string)}
}

func (s *ConfigStore) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.values[key]
	return v, ok
}

func (s *ConfigStore) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[key] = value
}

func (s *ConfigStore) Snapshot() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]string, len(s.values))
	for k, v := range s.values {
		out[k] = v
	}
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/mutex/08-config-store`.

</details>
